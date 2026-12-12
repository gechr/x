//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package terminal

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/cpu"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

const (
	// backgroundQueryTimeout bounds the wait for a terminal that answers
	// neither query. It is a fault backstop rather than a latency budget:
	// terminals that speak DA1 - effectively all of them - end the read as
	// soon as the reply lands, so this is only reached behind a pty with no
	// emulator on the other end, such as a CI runner or script(1). It is
	// generous enough for a DA1 round trip over a high-latency link, since
	// giving up early is the failure that leaks escape sequences.
	backgroundQueryTimeout = 500 * time.Millisecond
	// backgroundQuery asks for the background colour (OSC 11) and follows it
	// with a Primary Device Attributes request (DA1). Terminals answer queries
	// in order, so the DA1 reply marks the end of the batch: seeing it with no
	// OSC 11 reply before it means the terminal does not support the query,
	// which a timeout alone cannot distinguish from a terminal that is merely
	// slow. Reading through to DA1 also guarantees no reply is left behind in
	// the input buffer, where the shell would echo it once the process exits.
	backgroundQuery       = "\x1b]11;?\x1b\\\x1b[0c"
	backgroundResponse    = "\x1b]11;rgb:"
	maxBackgroundResponse = 128
	rgbComponentCount     = 3
	bitsPerHexDigit       = 4
)

// canQuery reports whether `f` is a terminal open for both writing the query
// and reading the reply. A standard stream reopened on the terminal in one
// direction, as with `exec 0</dev/tty`, passes isatty but cannot carry the
// exchange.
func canQuery(f *os.File) bool {
	if !Is(f) {
		return false
	}
	flags, err := unix.FcntlInt(f.Fd(), unix.F_GETFL, 0)
	return err == nil && flags&unix.O_ACCMODE == unix.O_RDWR && inForeground(f)
}

// inForeground reports whether job control lets the process query `f`: it is
// not the controlling terminal, or the process is in its foreground process
// group. A background process would be stopped with SIGTTOU.
func inForeground(f *os.File) bool {
	foreground, err := unix.IoctlGetInt(int(f.Fd()), unix.TIOCGPGRP)
	if err != nil {
		return errors.Is(err, unix.ENOTTY)
	}
	self, err := unix.Getpgid(0)
	return err == nil && ioctlPID(foreground) == self
}

// ioctlPID extracts the 32-bit pid_t an ioctl stored at the start of an int.
func ioctlPID(value int) int {
	if cpu.IsBigEndian {
		return value >> (strconv.IntSize - 32) //nolint:mnd // The width of pid_t.
	}
	return value
}

func queryBackground(f *os.File) (uint8, uint8, uint8, bool) {
	fd := int(f.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return 0, 0, 0, false
	}
	defer term.Restore(fd, state) //nolint:errcheck // Best-effort restoration after probing.

	if _, err := f.WriteString(backgroundQuery); err != nil {
		return 0, 0, 0, false
	}

	return parseBackgroundResponse(readQueryResponse(f, fd))
}

// readQueryResponse reads the terminal's replies to backgroundQuery, stopping
// at the DA1 reply that trails them. It reads a byte at a time so it consumes
// exactly the replies and no more, leaving any input the user typed ahead of
// them in the buffer rather than swallowing it in a bulk read.
func readQueryResponse(f *os.File, fd int) string {
	deadline := time.Now().Add(backgroundQueryTimeout)
	var response queryResponse
	buffer := make([]byte, 1)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}

		timeout := max(int(remaining.Milliseconds()), 1)
		//nolint:gosec // File descriptors fit PollFd.Fd.
		pollFDs := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		ready, err := unix.Poll(pollFDs, timeout)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil || ready == 0 {
			break
		}

		count, err := f.Read(buffer)
		if err != nil || count == 0 {
			break
		}
		if response.consume(buffer[0]) {
			break
		}
	}

	return response.background
}

func parseBackgroundResponse(response string) (uint8, uint8, uint8, bool) {
	_, after, ok := strings.Cut(response, backgroundResponse)
	if !ok {
		return 0, 0, 0, false
	}

	color := after
	end := strings.IndexAny(color, "\a\x1b")
	if end < 0 || (color[end] == '\x1b' && !strings.HasPrefix(color[end:], "\x1b\\")) {
		return 0, 0, 0, false
	}

	components := strings.Split(color[:end], "/")
	if len(components) != rgbComponentCount {
		return 0, 0, 0, false
	}

	red, ok := parseColorComponent(components[0])
	if !ok {
		return 0, 0, 0, false
	}
	green, ok := parseColorComponent(components[1])
	if !ok {
		return 0, 0, 0, false
	}
	blue, ok := parseColorComponent(components[2])
	if !ok {
		return 0, 0, 0, false
	}

	return red, green, blue, true
}

func parseColorComponent(component string) (uint8, bool) {
	if len(component) < 1 || len(component) > 4 {
		return 0, false
	}

	value, err := strconv.ParseUint(component, 16, 16)
	if err != nil {
		return 0, false
	}

	maximum := uint64(1)<<(bitsPerHexDigit*len(component)) - 1
	normalized := (value*colorChannelMaximum + maximum/2) / maximum
	//nolint:gosec // The rounded result is at most 255.
	return uint8(normalized), true
}
