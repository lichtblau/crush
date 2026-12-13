package dialog

import (
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

// TestDefaultHintLabels pins the Emacs-style key labels on every platform: no
// option is set, so this is the default every other test relies on.
func TestDefaultHintLabels(t *testing.T) {
	t.Parallel()

	sty := styles.CharmtonePantera()
	item := NewCommandItem(&sty, "test", "Test", "ctrl+p", nil)
	require.Equal(t, "C-p", item.InfoText())
	require.Contains(t, ansi.Strip(item.Render(120)), "C-p")

	h := help.New()
	bindings := []key.Binding{
		key.NewBinding(
			key.WithKeys("ctrl+p"),
			key.WithHelp("ctrl+p", "commands"),
		),
		key.NewBinding(
			key.WithKeys("ctrl+shift+v"),
			key.WithHelp("ctrl+shift+v", "paste text"),
		),
		key.NewBinding(
			key.WithKeys("alt+enter"),
			key.WithHelp("alt+enter", "submit"),
		),
		key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "mode"),
		),
		key.NewBinding(
			key.WithKeys("alt+p"),
			key.WithHelp("alt+p", "history"),
		),
		key.NewBinding(
			key.WithKeys("shift+enter"),
			key.WithHelp("shift+enter", "newline"),
		),
		key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "confirm"),
		),
	}
	got := ansi.Strip(shortHelpLine(&h, bindings, 120))
	require.Contains(t, got, "C-p commands")
	require.Contains(t, got, "C-S-v paste text")
	require.Contains(t, got, "M-RET submit")
	require.Contains(t, got, "S-TAB mode")
	require.Contains(t, got, "M-p history")
	require.Contains(t, got, "S-RET newline")
	require.Contains(t, got, "RET confirm")
}
