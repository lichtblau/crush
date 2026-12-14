package model

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/permission"
	"github.com/charmbracelet/crush/internal/ui/attachments"
	"github.com/charmbracelet/crush/internal/ui/util"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

// leadingSpaces counts the spaces at the start of a stripped line.
func leadingSpaces(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

// drawStatusLines draws the status bar into a screen buffer and returns the
// visible content of each row.
func drawStatusLines(t *testing.T, st *Status, w, h int) []string {
	t.Helper()
	scr := uv.NewScreenBuffer(w, h)
	st.Draw(scr, uv.Rect(0, 0, w, h))
	lines := strings.Split(ansi.Strip(scr.Render()), "\n")
	return lines
}

func TestStatusDrawWrapsShortHelp(t *testing.T) {
	t.Parallel()
	u := newPrismTestUI()
	u.attachments = attachments.New(nil, attachments.Keymap{})
	st := u.status
	st.helpKm = u
	st.SetMode(uiInputModePlan, permission.PermissionModeNormal)
	lines := drawStatusLines(t, st, 60, 2)
	require.Contains(t, lines[0], "PLAN")
	require.NotContains(t, lines[0], "…")
	require.NotEmpty(t, strings.TrimSpace(lines[1]))
	require.Equal(t, badgeLeftInset+lipgloss.Width(st.modeBadge())+1+u.com.Styles.Status.Help.GetPaddingLeft(), leadingSpaces(lines[1]))
}

func TestStatusDrawUsesDOSShortcutTiles(t *testing.T) {
	t.Parallel()
	u := newPrismTestUI()
	u.attachments = attachments.New(nil, attachments.Keymap{})
	u.status.helpKm = u
	screen := uv.NewScreenBuffer(100, 2)
	u.status.Draw(screen, screen.Bounds())
	rendered := screen.Render()
	require.Regexp(t, `48;2;0;0;0[;m]`, rendered)
	require.Regexp(t, `48;2;112;199;203[;m]`, rendered)
	require.Contains(t, ansi.Strip(rendered), "C-")
	require.Equal(t, "C", screen.CellAt(0, 0).Content)
	require.Equal(t, "f", screen.CellAt(6, 0).Content)
	require.Equal(t, screen.CellAt(6, 0).Style.Bg, screen.CellAt(17, 0).Style.Bg)
	require.Equal(t, screen.CellAt(0, 0).Style.Bg, screen.CellAt(99, 1).Style.Bg)
}

func TestStatusDrawExpandedHelpRowsAlignWithBadge(t *testing.T) {
	t.Parallel()

	u := newPrismTestUI()
	u.attachments = attachments.New(nil, attachments.Keymap{})
	st := u.status
	st.helpKm = u
	st.SetWidth(100)
	st.ToggleHelp()
	st.SetMode(uiInputModePlan, permission.PermissionModeNormal)

	lines := drawStatusLines(t, st, 100, 6)
	require.True(t, strings.HasPrefix(lines[0], strings.Repeat(" ", badgeLeftInset)+" "+"PLAN"),
		"the badge row must start with the badge inset and its padding: %q", lines[0])

	// Every subsequent help row must start at the same column as the hints
	// on the badge row: badge inset + badge width + separator + help padding.
	badge := st.modeBadge()
	wantHintsCol := badgeLeftInset + lipgloss.Width(badge) + 1 + u.com.Styles.Status.Help.GetPaddingLeft()
	for i, line := range lines[1:] {
		if strings.TrimSpace(line) == "" {
			break
		}
		require.Equal(t, wantHintsCol, leadingSpaces(line),
			"expanded help row %d must align with the badge row hints", i+1)
	}
}

func TestStatusDrawExpandedHelpRowsAlignWithoutBadge(t *testing.T) {
	t.Parallel()

	u := newPrismTestUI()
	u.attachments = attachments.New(nil, attachments.Keymap{})
	st := u.status
	st.helpKm = u
	st.SetWidth(100)
	st.ToggleHelp()
	st.SetMode(uiInputModeCode, permission.PermissionModeNormal)

	lines := drawStatusLines(t, st, 100, 6)
	wantCol := u.com.Styles.Status.Help.GetPaddingLeft()
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			break
		}
		require.Equal(t, wantCol, leadingSpaces(line),
			"expanded help row %d must align with the first row", i)
	}
}

func TestMessageAreaDoesNotHideStatusBar(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.keyMap = DefaultKeyMap()
	u.attachments = attachments.New(nil, attachments.Keymap{})
	u.com.Workspace = &testWorkspace{cfg: &config.Config{Options: &config.Options{}}}
	u.status.helpKm = u
	u.width, u.height = 100, 30
	u.updateLayoutAndSize()
	u.status.Show(util.InfoMsg{Type: util.InfoTypePlan, Msg: planModeBannerMsg})

	screen := uv.NewScreenBuffer(100, 30)
	u.drawBackdrop(screen, screen.Bounds())
	lines := strings.Split(ansi.Strip(screen.Render()), "\n")
	messageLine := lines[u.layout.message.Min.Y]
	statusLine := lines[u.layout.status.Min.Y]
	require.Contains(t, messageLine, planModeBannerMsg)
	require.Contains(t, statusLine, "commands")
	require.NotContains(t, statusLine, planModeBannerMsg)
}
