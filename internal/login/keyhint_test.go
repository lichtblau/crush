package login

import (
	"testing"

	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/ui/keyhint"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

// The sign-in TUI is started by its own command, so it has to pick up the
// tui.key_glyphs option the same way the main TUI does.
func TestAuthTUIHintsFollowKeyGlyphsOption(t *testing.T) {
	t.Cleanup(func() { keyhint.Configure(nil) })

	tests := []struct {
		name    string
		glyphs  bool
		cancel  string
		proceed string
	}{
		{name: "on", glyphs: true, cancel: "⌃g cancel", proceed: "enter continue"},
		{name: "off", glyphs: false, cancel: "C-g cancel", proceed: "RET continue"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			glyphs := tt.glyphs
			keyhint.Configure(&config.Config{Options: &config.Options{TUI: &config.TUIOptions{KeyGlyphs: &glyphs}}})

			m := newAuthModel(PlatformHyper, func() flow { return fakeCodeEntryFlow{} })

			view := ansi.Strip(m.content())
			require.Contains(t, view, tt.cancel)
			require.Contains(t, view, tt.proceed)
		})
	}
}
