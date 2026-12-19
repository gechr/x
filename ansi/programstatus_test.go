package ansi_test

import (
	"testing"

	"github.com/gechr/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestSetProgramStatus(t *testing.T) {
	assert.Equal(
		t,
		"\x1b]7501;state=working:progress=40:app=demo:title=YnVpbGQ=\x07",
		ansi.SetProgramStatus(ansi.ProgramStatus{
			State:       ansi.ProgramStateWorking,
			App:         "demo",
			Progress:    40,
			HasProgress: true,
			Title:       "build",
		}),
	)
	// The title is base64-encoded, with the newline replaced by a space.
	assert.Equal(
		t,
		"\x1b]7501;state=blocked:kind=question:title=YSBi\x07",
		ansi.SetProgramStatus(ansi.ProgramStatus{
			State: ansi.ProgramStateBlocked,
			Kind:  ansi.ProgramStatusKindQuestion,
			Title: "a\nb",
		}),
	)
	assert.Empty(t, ansi.SetProgramStatus(ansi.ProgramStatus{State: "unknown"}))
}

func TestClearProgramStatus(t *testing.T) {
	assert.Equal(t, "\x1b]7501;state=clear\x07", ansi.ClearProgramStatus)
	assert.Equal(t, "\x1b]7501;state=clear:id=job-1\x07", ansi.ClearProgramStatusID("job-1"))
	assert.Empty(t, ansi.ClearProgramStatusID("bad id"))
	assert.Equal(t, "\x1b]7501;?\x07", ansi.RequestProgramStatusSupport)
}
