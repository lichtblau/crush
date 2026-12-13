package logout

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/ui/keyhint"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

// The logout TUIs are started by their own command, so they have to pick up
// the tui.key_glyphs option the same way the main TUI does.
func TestLogoutTUIHintsFollowKeyGlyphsOption(t *testing.T) {
	t.Cleanup(func() { keyhint.Configure(nil) })

	tests := []struct {
		name    string
		glyphs  bool
		cancel  string
		confirm string
	}{
		{name: "on", glyphs: true, cancel: "⌃g cancel", confirm: "enter confirm"},
		{name: "off", glyphs: false, cancel: "C-g cancel", confirm: "RET confirm"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			glyphs := tt.glyphs
			keyhint.Configure(&config.Config{Options: &config.Options{TUI: &config.TUIOptions{KeyGlyphs: &glyphs}}})

			choose := newChooseModel("Log out of which platform?", []string{"hyper", "copilot"})
			chooseView := ansi.Strip(choose.content())
			require.Contains(t, chooseView, tt.cancel)
			require.Contains(t, chooseView, tt.confirm)

			confirm := newConfirmModel("Log out of hyper?")
			confirmView := ansi.Strip(confirm.content())
			require.Contains(t, confirmView, tt.cancel)
			require.Contains(t, confirmView, tt.confirm)
		})
	}
}

func TestLogoutTUICancelKeys(t *testing.T) {
	for _, tc := range []struct {
		key   tea.KeyPressMsg
		quits bool
	}{
		{tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl}, true},
		{tea.KeyPressMsg{Code: tea.KeyEscape}, true},
		{tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, false},
	} {
		t.Run(tc.key.String(), func(t *testing.T) {
			choose := newChooseModel("Log out of which platform?", []string{"hyper", "copilot"})
			next, cmd := choose.Update(tc.key)
			result := next.(chooseModel)
			require.Equal(t, tc.quits, result.quitting)
			require.Equal(t, -1, result.chosen, "cancel must not select an option")
			require.Equal(t, tc.quits, cmd != nil)

			confirm := newConfirmModel("Log out of hyper?")
			next, cmd = confirm.Update(tc.key)
			decision := next.(confirmModel)
			require.Equal(t, tc.quits, decision.quitting)
			require.False(t, decision.answered, "cancel must not answer the prompt")
			require.Equal(t, tc.quits, cmd != nil)
		})
	}
}
