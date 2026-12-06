package emulator

import (
	"slices"

	"github.com/gechr/x/set"
)

// Recognized terminal emulator names, as returned by [Detect].
const (
	Alacritty       = "alacritty"
	AppleTerminal   = "apple-terminal"
	Cmux            = "cmux"
	ConEmu          = "conemu"
	Contour         = "contour"
	Foot            = "foot"
	Ghostty         = "ghostty"
	GNOMETerminal   = "gnome-terminal"
	Herdr           = "herdr"
	Hyper           = "hyper"
	ITerm2          = "iterm2"
	JetBrains       = "jetbrains"
	Kitty           = "kitty"
	Konsole         = "konsole"
	Mintty          = "mintty"
	Rex             = "rex"
	Rio             = "rio"
	Screen          = "screen"
	ST              = "st"
	Tabby           = "tabby"
	Terminator      = "terminator"
	Termux          = "termux"
	Tilix           = "tilix"
	Tmux            = "tmux"
	URxvt           = "urxvt"
	VSCode          = "vscode"
	Warp            = "warp"
	WezTerm         = "wezterm"
	WindowsTerminal = "windows-terminal"
	Zed             = "zed"
)

var knownEmulators = []string{
	Alacritty,
	AppleTerminal,
	Cmux,
	ConEmu,
	Contour,
	Foot,
	Ghostty,
	GNOMETerminal,
	Herdr,
	Hyper,
	ITerm2,
	JetBrains,
	Kitty,
	Konsole,
	Mintty,
	Rex,
	Rio,
	Screen,
	ST,
	Tabby,
	Terminator,
	Termux,
	Tilix,
	Tmux,
	URxvt,
	VSCode,
	Warp,
	WezTerm,
	WindowsTerminal,
	Zed,
}

var knownEmulatorSet = set.New(knownEmulators...)

// Known returns the set of recognized terminal emulator names.
func Known() []string {
	return slices.Clone(knownEmulators)
}

// IsKnown reports whether `name` matches a known terminal emulator.
func IsKnown(name string) bool {
	return knownEmulatorSet.Contains(name)
}
