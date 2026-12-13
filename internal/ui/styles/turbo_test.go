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
	palette, err := ExportResolvedPalette("turbo-blue")
	require.NoError(t, err)
	require.Equal(t, "turbo-blue", palette.Base)
}
