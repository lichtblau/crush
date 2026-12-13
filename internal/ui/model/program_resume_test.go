package model

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"
)

func TestProgramResume(t *testing.T) {
	u := newProgramStatusUI(t)
	resume := func() *tea.ProgramResume {
		var v tea.View
		u.applyTerminalStatus(&v)
		return v.ProgramResume
	}
	require.Nil(t, resume(), "no command set")

	u.SetResumeCommand([]string{"crush", "--data-dir", "/data"})
	require.Equal(t, &tea.ProgramResume{Args: []string{"crush", "--data-dir", "/data", "--session", "s1"}}, resume())

	u.session = nil
	require.Equal(t, &tea.ProgramResume{Args: []string{"crush", "--data-dir", "/data"}}, resume())

	// The user quits with C-x C-c, so the terminal forgets the command.
	cmd := updateKeys(u, ctrlKey('x'), ctrlKey('c'))
	require.Equal(t, []tea.Msg{tea.QuitMsg{}}, runCmdSync(cmd))
	require.False(t, u.dialog.HasDialogs())
	require.True(t, u.quitting)
	require.Nil(t, resume())
}
