package styles

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/require"
)

func TestTurboBlue(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	style, err := LoadTheme("turbo-blue")
	require.NoError(t, err)
	require.Equal(t, lipgloss.Color("#000080"), style.Background)
	require.Equal(t, lipgloss.Color("#e5e5e5"), style.Sidebar.Surface.GetBackground())
	require.Equal(t, lipgloss.Color("#ffffff"), style.Status.ShortcutKey.GetForeground())
	require.Equal(t, lipgloss.Color("#ffff55"), style.Header.Diagonals.GetForeground())
	require.Equal(t, lipgloss.Color("#55ffff"), style.Header.DiagonalsTrack.GetForeground())
	require.Equal(t, lipgloss.DoubleBorder(), style.Dialog.View.GetBorderStyle())
	require.Equal(t, lipgloss.NormalBorder(), style.Messages.PlanBox.GetBorderStyle())
	require.Equal(t, lipgloss.DoubleBorder(), style.Terminal.BorderFocused.GetBorderStyle())
	defaultStyle := CharmtonePantera()
	require.Equal(t, defaultStyle.Dialog.View.GetHorizontalFrameSize(), style.Dialog.View.GetHorizontalFrameSize())
	require.Equal(t, defaultStyle.Dialog.View.GetVerticalFrameSize(), style.Dialog.View.GetVerticalFrameSize())

	for name, chip := range map[string]lipgloss.Style{
		"file picker": style.FilePicker.Selected,
		"completion":  style.Completions.Focused,
		"plan":        style.Status.ModeBadgePlan,
		"normal":      style.Status.ModeBadgeNormal,
		"yolo":        style.Status.ModeBadgeYolo,
		"sysadmin":    style.Status.ModeBadgeSysadmin,
	} {
		require.GreaterOrEqual(t, wcagContrast(chip.GetForeground(), chip.GetBackground()), 4.5, name)
	}
	require.GreaterOrEqual(t, wcagContrast(style.Help.ShortKey.GetForeground(), style.Background), 4.5)
	require.GreaterOrEqual(t, contrastRatio(*style.Markdown.Code.Color, *style.Markdown.Code.BackgroundColor), 4.5)
	for _, block := range []struct{ foreground, background *string }{
		{style.Markdown.CodeBlock.Color, style.Markdown.CodeBlock.BackgroundColor},
		{style.PlanMarkdown.CodeBlock.Color, style.PlanMarkdown.CodeBlock.BackgroundColor},
		{style.Markdown.CodeBlock.Chroma.Text.Color, style.Markdown.CodeBlock.Chroma.Background.BackgroundColor},
	} {
		require.NotNil(t, block.background)
		require.Equal(t, "#000024", *block.background)
		require.GreaterOrEqual(t, contrastRatio(*block.foreground, *block.background), 4.5)
	}
	palette, err := ExportResolvedPalette("turbo-blue")
	require.NoError(t, err)
	require.Equal(t, "turbo-blue", palette.Base)
}
