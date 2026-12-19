package ansi

import xansi "github.com/charmbracelet/x/ansi"

// ProgramStatus describes a terminal program status report (OSC 7501).
// Every report replaces the addressed record, so repeat App and Title on
// each update. Progress is indeterminate unless HasProgress is true.
type ProgramStatus = xansi.ProgramStatus

// ProgramState describes a program's current activity.
type ProgramState = xansi.ProgramState

// ProgramStatusKind describes why a blocked program needs user input.
type ProgramStatusKind = xansi.ProgramStatusKind

// Program states.
const (
	ProgramStateIdle    = xansi.ProgramStateIdle
	ProgramStateWorking = xansi.ProgramStateWorking
	ProgramStateDone    = xansi.ProgramStateDone
	ProgramStateBlocked = xansi.ProgramStateBlocked
	ProgramStateError   = xansi.ProgramStateError
	ProgramStateClear   = xansi.ProgramStateClear
)

// Reasons a blocked program needs user input.
const (
	ProgramStatusKindPermission = xansi.ProgramStatusKindPermission
	ProgramStatusKindQuestion   = xansi.ProgramStatusKindQuestion
	ProgramStatusKindAuth       = xansi.ProgramStatusKindAuth
)

// ClearProgramStatus removes every program status record on the terminal.
const ClearProgramStatus = xansi.ClearProgramStatus

// RequestProgramStatusSupport asks the terminal whether it supports program
// status reports. A supporting terminal replies with OSC 7501 ; ? ST.
const RequestProgramStatusSupport = xansi.RequestProgramStatusSupport

// SetProgramStatus returns the OSC 7501 sequence for `status`. Control
// characters in the title and message become spaces, and both are truncated
// to the protocol limits. It returns an empty string if the state is unknown
// or the ID is invalid.
func SetProgramStatus(status ProgramStatus) string {
	return xansi.SetProgramStatus(status)
}

// ClearProgramStatusID returns the sequence that removes the record with
// `id` and every record beneath it. An empty `id` removes every record. It
// returns an empty string if `id` is invalid.
func ClearProgramStatusID(id string) string {
	return xansi.ClearProgramStatusID(id)
}
