package model

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/attachments"
	"github.com/charmbracelet/crush/internal/ui/keyhint"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

// setKeyGlyphs applies the tui.key_glyphs option for the test and puts the
// default back afterwards.
func setKeyGlyphs(t *testing.T, on bool) {
	t.Helper()
	keyhint.Configure(&config.Config{Options: &config.Options{TUI: &config.TUIOptions{KeyGlyphs: &on}}})
	t.Cleanup(func() { keyhint.Configure(nil) })
}

// labelKeyMap is a help keymap that renders exactly the given bindings.
type labelKeyMap struct {
	bindings []key.Binding
}

func (m labelKeyMap) ShortHelp() []key.Binding { return m.bindings }

func (m labelKeyMap) FullHelp() [][]key.Binding { return [][]key.Binding{m.bindings} }

// TestHintSurfacesFollowKeyGlyphsOption renders every hint surface the model
// draws itself under both values of tui.key_glyphs. Setting the option lets
// the glyph path run on whatever platform executes the test.
func TestHintSurfacesFollowKeyGlyphsOption(t *testing.T) {
	tests := []struct {
		name       string
		glyphs     bool
		header     string
		onboarding string
		pills      string
		quit       string
		paste      string
		mode       string
		gone       []string
	}{
		{
			name:       "on",
			glyphs:     true,
			header:     "⌃c i",
			onboarding: "⌥x",
			pills:      "⌃c t",
			quit:       "⌃x ⌃c",
			paste:      "⌃⇧v",
			mode:       "⌃c tab",
			gone:       []string{"ctrl", "shift", "alt"},
		},
		{
			name:       "off",
			glyphs:     false,
			header:     "C-c i",
			onboarding: "M-x",
			pills:      "C-c t",
			quit:       "C-x C-c",
			paste:      "C-S-v",
			mode:       "C-c TAB",
			gone:       []string{"⌃", "⌥", "⇧"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setKeyGlyphs(t, tt.glyphs)

			t.Run("header", func(t *testing.T) {
				u := newPrismTestUI()

				got := renderHeaderDetails(u.com, u.session, 0, false, true, 120, nil, nil, "", 0, 0, 0)

				require.Contains(t, ansi.Strip(got), tt.header)
			})

			t.Run("onboarding", func(t *testing.T) {
				u := newTestUI()
				u.keyMap = DefaultKeyMap()
				u.com.Workspace = &testWorkspace{cfg: &config.Config{
					Options: &config.Options{InitializeAs: "AGENTS.md"},
				}}

				require.Contains(t, ansi.Strip(u.initializeView()), tt.onboarding)
			})

			t.Run("pills", func(t *testing.T) {
				u := newTestUI()
				u.keyMap = DefaultKeyMap()
				u.session = &session.Session{
					ID:    "s1",
					Todos: []session.Todo{{Content: "a", Status: session.TodoStatusPending}},
				}
				u.updateLayoutAndSize()
				u.renderPills()

				require.Contains(t, ansi.Strip(u.pillsView), tt.pills)
			})

			t.Run("status bar", func(t *testing.T) {
				u := newPrismTestUI()
				st := u.status
				st.helpKm = labelKeyMap{bindings: []key.Binding{
					key.NewBinding(
						key.WithKeys("ctrl+shift+v"),
						key.WithHelp("ctrl+shift+v", "paste text"),
					),
				}}
				st.SetWidth(80)

				lines := drawStatusLines(t, st, 80, 2)
				require.Contains(t, strings.Join(lines, "\n"), tt.paste+" paste text")
			})

			t.Run("help views", func(t *testing.T) {
				u := newTestUI()
				u.keyMap = DefaultKeyMap()
				u.keyMap.Editor.PasteText = key.NewBinding(
					key.WithKeys("ctrl+shift+v"),
					key.WithHelp("ctrl+shift+v", "paste text"),
				)
				u.attachments = attachments.New(nil, attachments.Keymap{})
				u.com.Workspace = &testWorkspace{cfg: &config.Config{}}

				h := help.New()
				h.SetWidth(200)

				// The help styles key and description separately, so the
				// pairs only line up once the escapes are gone.
				short := ansi.Strip(h.View(keyhint.Wrap(u)))
				h.ShowAll = true
				full := ansi.Strip(h.View(keyhint.Wrap(u)))

				require.Contains(t, short, tt.quit+" quit", "short help should follow the option")
				require.Contains(t, short, tt.mode+" cycle mode", "short help should follow the option")
				require.Contains(t, full, tt.quit+" quit", "full help should follow the option")
				normalizedFull := strings.Join(strings.Fields(full), " ")
				require.Contains(t, normalizedFull, tt.paste+" paste text", "full help should follow the option")

				// Every other hint has to agree with the ones checked above.
				for name, view := range map[string]string{"short": short, "full": full} {
					for _, spelled := range tt.gone {
						require.NotContains(t, view, spelled, "%s help still shows %q", name, spelled)
					}
				}
			})
		})
	}
}
