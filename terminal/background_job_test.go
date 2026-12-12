//go:build darwin || linux

package terminal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

// jobRoleEnv selects the role of a re-executed test binary.
const jobRoleEnv = "X_TERMINAL_TEST_JOB_ROLE"

// Only the foreground process group may query the controlling terminal. The
// setup mirrors a command run in its own process group on a pseudo-terminal.
func TestCanQuery_JobControl(t *testing.T) {
	switch os.Getenv(jobRoleEnv) {
	case "leader":
		os.Exit(runJobLeader())
	case "member":
		reportCanQuery()
		os.Exit(0)
	}

	_, path := openPTYPair(t)
	tty, err := os.OpenFile(path, os.O_RDWR|unix.O_NOCTTY, 0)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, tty.Close()) })

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCanQuery_JobControl$")
	cmd.Env = append(os.Environ(), jobRoleEnv+"=leader")
	cmd.Stdin = tty
	cmd.Stderr = tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	cmd.WaitDelay = time.Second
	output, err := cmd.Output()
	require.NoError(t, err)
	require.Equal(t, "leader=true\nmember=false\n", string(output))
}

// runJobLeader leads the session in the terminal's foreground process group and
// spawns a member in a background group, returning its exit code.
func runJobLeader() int {
	fmt.Print("leader=")
	reportCanQuery()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCanQuery_JobControl$")
	cmd.Env = append(os.Environ(), jobRoleEnv+"=member")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	fmt.Print("member=")
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// reportCanQuery prints whether stderr, the controlling terminal, can be
// queried.
func reportCanQuery() {
	fmt.Println(canQuery(os.Stderr))
}

// The kernel stores TIOCGPGRP's pid_t in the first 32 bits of the int.
func TestIoctlPID(t *testing.T) {
	var value int
	*(*int32)(unsafe.Pointer(&value)) = 12345
	require.Equal(t, 12345, ioctlPID(value))
}
