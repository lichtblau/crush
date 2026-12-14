package model

import (
	"image"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/charmbracelet/crush/internal/ui/attachments"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

// As the landing page shrinks it drops its padding first, then the
// status columns and the model info, and keeps the working directory
// longest.
func TestLandingViewShrinksInOrder(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.state = uiLanding
	u.com.Workspace = &testWorkspace{cfg: &config.Config{
		Options:   &config.Options{},
		Providers: csync.NewMap[string, config.ProviderConfig](),
	}}
	render := func(h int) []string {
		u.layout.main = image.Rect(0, 0, 80, h)
		// Only the rows that fit the area are drawn.
		lines := strings.Split(ansi.Strip(u.landingView()), "\n")
		return lines[:min(len(lines), h)]
	}

	full := strings.Join(render(20), "\n")
	require.Contains(t, full, "LSPs")
	require.Contains(t, full, "crush-test")

	fullHeight := landingFullHeight(lipgloss.Height(u.modelInfo(80)))
	for h := 1; h < 20; h++ {
		lines := render(h)
		out := strings.Join(lines, "\n")
		require.Containsf(t, out, "crush-test", "h=%d: working directory dropped:\n%s", h, out)
		if h < fullHeight && strings.Contains(out, "LSPs") {
			require.NotEqualf(t, "", strings.TrimSpace(lines[0]), "h=%d: padding kept over the status columns:\n%s", h, out)
		}
	}
	require.NotContains(t, strings.Join(render(4), "\n"), "LSPs", "status columns go before the model info")
}

func TestLandingLayoutStartsAtTopRow(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.state = uiLanding
	u.com.Workspace = &testWorkspace{cfg: &config.Config{
		Options:   &config.Options{},
		Providers: csync.NewMap[string, config.ProviderConfig](),
	}}
	fullHeight := landingFullHeight(lipgloss.Height(u.modelInfo(76)))
	require.Equal(t, 1, lipgloss.Height(u.modelInfo(76)), "test expects one-row model info")

	l := u.generateLayout(80, 24)
	require.Zero(t, l.header.Min.Y)
	require.GreaterOrEqual(t, l.main.Dy(), fullHeight)

	for h := 10; h <= 40; h++ {
		l := u.generateLayout(80, h)
		require.Zerof(t, l.header.Min.Y, "h=%d", h)
	}
}

func TestLandingLayoutSidebarAvailability(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name         string
		width        int
		height       int
		forceCompact bool
		wantSidebar  bool
	}{
		{name: "wide", width: 140, height: 45, wantSidebar: true},
		{name: "narrow", width: 119, height: 45},
		{name: "short", width: 140, height: 29},
		{name: "compact preference", width: 140, height: 45, forceCompact: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u := newTestUI()
			u.state = uiLanding
			u.forceCompactMode = tt.forceCompact
			layout := u.generateLayout(tt.width, tt.height)
			require.Equal(t, tt.wantSidebar, !layout.sidebar.Empty())
		})
	}
}

func TestLandingDrawsSidebarWithoutSessionOrDuplicateDetails(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.state = uiLanding
	u.keyMap = DefaultKeyMap()
	u.attachments = attachments.New(nil, attachments.Keymap{})
	u.com.Workspace = &testWorkspace{cfg: &config.Config{
		Options:   &config.Options{},
		Providers: csync.NewMap[string, config.ProviderConfig](),
	}}
	u.status.helpKm = u
	u.width, u.height = 140, 45
	u.updateLayoutAndSize()

	require.NotEmpty(t, u.layout.sidebar)
	require.Empty(t, u.landingView())
	screen := uv.NewScreenBuffer(u.width, u.height)
	u.drawBackdrop(screen, screen.Bounds())
	rendered := ansi.Strip(screen.Render())

	require.Nil(t, u.session)
	require.Contains(t, rendered, "New Session")
	require.Equal(t, 1, strings.Count(rendered, "crush-test"))
	require.Equal(t, 1, strings.Count(rendered, "LSPs"))
}
