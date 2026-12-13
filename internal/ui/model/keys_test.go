package model

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"
)

func ctrlKey(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl} }

// letterKey includes the text Bubble Tea supplies for an unmodified letter.
func letterKey(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Text: string(code)} }

// updateKeys sends each stroke as its own event and returns the commands
// without running them, just as Update leaves execution to the event loop.
func updateKeys(u *UI, keys ...tea.KeyPressMsg) tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(keys))
	for _, key := range keys {
		_, cmd := u.Update(key)
		cmds = append(cmds, cmd)
	}
	return tea.Sequence(cmds...)
}

func TestSuspendWhileAgentIsBusy(t *testing.T) {
	t.Parallel()
	u := newPrismTestUI()
	u.agentBusyCache.val = true
	require.True(t, u.isAgentBusy())
	cmd := u.handleKeyPressMsg(ctrlKey('z'))
	require.NotNil(t, cmd)
	require.IsType(t, tea.SuspendMsg{}, cmd())
}

// Terminals without extended key reports often send ESC CR for
// shift+enter, which arrives as alt+enter.
func TestEditorNewlineKeys(t *testing.T) {
	t.Parallel()

	newline := DefaultKeyMap().Editor.Newline
	for _, msg := range []tea.KeyPressMsg{
		{Code: tea.KeyEnter, Mod: tea.ModShift},
		{Code: tea.KeyEnter, Mod: tea.ModAlt},
		{Code: 'j', Mod: tea.ModCtrl},
	} {
		require.True(t, key.Matches(msg, newline), msg.String())
	}
	require.False(t, key.Matches(tea.KeyPressMsg{Code: tea.KeyEnter}, newline))
}
