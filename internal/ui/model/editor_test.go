package model

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/catwalk/v3/pkg/catwalk"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/message"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/completions"
	"github.com/charmbracelet/crush/internal/ui/dialog"
	"github.com/charmbracelet/crush/internal/workspace"
	"github.com/stretchr/testify/require"
)

func TestEditorFileMsg(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		content string
		want    string
	}{
		{"emptied buffer reports empty text", "", ""},
		{"whitespace-only buffer reports empty text", "\n \n\t\n", ""},
		{"edited text keeps inner newlines", "line one\nline two\n", "line one\nline two"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "msg.md")
			require.NoError(t, os.WriteFile(path, []byte(tt.content), 0o644))

			msg, ok := editorFileMsg(path).(openEditorMsg)
			require.True(t, ok, "editor result must reach the composer even when empty")
			require.Equal(t, tt.want, msg.Text)
		})
	}
}

func TestEditorFileMsgUnreadableFile(t *testing.T) {
	t.Parallel()

	msg := editorFileMsg(filepath.Join(t.TempDir(), "missing.md"))
	_, isEditorMsg := msg.(openEditorMsg)
	require.False(t, isEditorMsg, "a failed read must not overwrite the composer")
}

func TestOpenEditorMsgClearsComposer(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.dialog = dialog.NewOverlay()
	u.textarea.SetValue("a message typed before opening the editor")

	updated, _ := u.Update(openEditorMsg{Text: ""})
	ui, ok := updated.(*UI)
	require.True(t, ok)
	require.Empty(t, ui.textarea.Value())
}

func TestOpenEditorMsgReplacesComposer(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.dialog = dialog.NewOverlay()
	u.textarea.SetValue("original")

	updated, _ := u.Update(openEditorMsg{Text: "edited in vim"})
	ui, ok := updated.(*UI)
	require.True(t, ok)
	require.Equal(t, "edited in vim", ui.textarea.Value())
}

func TestPromptEmacsVerticalMovement(t *testing.T) {
	t.Parallel()

	u := newSelectionTestUI()
	u.keyMap = DefaultKeyMap()
	u.com.Workspace = &testWorkspace{}
	u.session = &session.Session{ID: "current"}
	u.promptHistory.messages = []string{"older prompt"}
	u.promptHistory.index = -1

	const draft = "first line\n@file"
	u.textarea.SetValue(draft)
	u.textarea.MoveToEnd()
	u.textarea.SetCursorColumn(2)

	sty := u.com.Styles.Completions
	u.completions = completions.New(sty.Normal, sty.Focused, sty.Match)
	u.completions.SetItems([]completions.FileCompletionValue{{Path: "file.go"}, {Path: "file_test.go"}}, nil)
	u.completionsOpen = true
	u.completionsStartIndex = len("first line\n")

	initialCompletion := u.completions.Render()
	u.handleKeyPressMsg(ctrlKey('p'))
	require.True(t, u.completionsOpen)
	require.NotEqual(t, initialCompletion, u.completions.Render(), "C-p changes the highlighted completion")
	require.Equal(t, 1, u.textarea.Line(), "completion navigation does not move point")
	require.Equal(t, 2, u.textarea.Column())
	u.handleKeyPressMsg(ctrlKey('n'))
	require.Equal(t, initialCompletion, u.completions.Render(), "C-n moves back to the original completion")
	require.Equal(t, draft, u.textarea.Value())

	u.handleKeyPressMsg(ctrlKey('g'))
	require.False(t, u.completionsOpen)
	u.handleKeyPressMsg(ctrlKey('p'))
	require.Equal(t, 0, u.textarea.Line())
	require.Equal(t, 2, u.textarea.Column())
	require.False(t, u.completionsOpen)
	require.False(t, u.dialog.HasDialogs())

	u.handleKeyPressMsg(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	require.Equal(t, 1, u.textarea.Line())
	require.Equal(t, 2, u.textarea.Column())
	require.True(t, u.hasSession())

	u.textarea.MoveToBegin()
	u.handleKeyPressMsg(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	require.Equal(t, draft, u.textarea.Value())
	require.Equal(t, -1, u.promptHistory.index)

	u.handleKeyPressMsg(tea.KeyPressMsg{Code: tea.KeyUp})
	require.Equal(t, "older prompt", u.textarea.Value())
}

func TestPromptEmacsHorizontalMovement(t *testing.T) {
	t.Parallel()

	u := newSelectionTestUI()
	u.keyMap = DefaultKeyMap()
	u.com.Workspace = &testWorkspace{}
	u.agentReady = true
	u.agentModel = workspace.AgentModel{
		CatwalkCfg: catwalk.Model{ID: "vision", Capabilities: catwalk.Capabilities{Vision: true}},
		ModelCfg:   config.SelectedModel{Model: "vision"},
	}
	u.textarea.SetValue("one two")
	u.textarea.MoveToBegin()
	require.True(t, u.currentModelSupportsImages())

	u.handleKeyPressMsg(tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
	require.Equal(t, 1, u.textarea.Column())
	require.Equal(t, "one two", u.textarea.Value())
	require.False(t, u.dialog.HasDialogs())

	forwardWord := tea.KeyPressMsg{Code: 'f', Mod: tea.ModAlt}
	require.Equal(t, "alt+f", forwardWord.String())
	u.handleKeyPressMsg(forwardWord)
	require.Equal(t, 3, u.textarea.Column())
	require.Equal(t, "one two", u.textarea.Value())
	require.False(t, u.dialog.HasDialogs())

	u.handleKeyPressMsg(tea.KeyPressMsg{Code: 'b', Mod: tea.ModAlt})
	require.Equal(t, 0, u.textarea.Column())

	u.handleKeyPressMsg(tea.KeyPressMsg{Code: 'a', Mod: tea.ModAlt})
	require.False(t, u.dialog.HasDialogs(), "M-a no longer opens the attachment picker")
	updateKeys(u, ctrlKey('c'), letterKey('a'))
	require.True(t, u.dialog.ContainsDialog(dialog.FilePickerID))
	require.Equal(t, 0, u.textarea.Column())
	require.Equal(t, "one two", u.textarea.Value())
}

func TestPromptCtrlDDeletesWithoutQuitting(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		text     string
		wantText string
		focus    uiFocusState
		hasDraft bool
	}{
		{name: "empty prompt", focus: uiFocusEditor},
		{name: "forward delete", focus: uiFocusEditor, text: "ab", wantText: "b"},
		{name: "delete last character", focus: uiFocusEditor, text: "a"},
		{name: "attachment draft", focus: uiFocusEditor, hasDraft: true},
		{name: "chat focus", focus: uiFocusMain},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			u := newSelectionTestUI()
			u.keyMap = DefaultKeyMap()
			u.isCompact = true
			u.focus = tc.focus
			u.textarea.SetValue(tc.text)
			u.textarea.MoveToBegin()
			if tc.hasDraft {
				u.attachments.Update(message.Attachment{FilePath: "draft.txt"})
			}

			_, cmd := u.Update(ctrlKey('d'))
			require.False(t, u.quitting)
			require.NotContains(t, runCmdSync(cmd), tea.QuitMsg{})
			require.False(t, u.dialog.HasDialogs())
			require.False(t, u.detailsOpen)
			require.Equal(t, tc.wantText, u.textarea.Value())
		})
	}
}
