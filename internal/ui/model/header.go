package model

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/x/nerdfont"
	"github.com/charmbracelet/crush/internal/fsext"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/common"
	"github.com/charmbracelet/crush/internal/ui/keyhint"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/crush/internal/usage"
	"github.com/charmbracelet/crush/internal/version"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

const (
	headerDiag           = "╱"
	minHeaderDiags       = 3
	leftPadding          = 1
	rightPadding         = 1
	diagToDetailsSpacing = 1 // space between diagonal pattern and details section
)

func renderHeaderDiagonals(width int, used, contextWindow int64, fill, track lipgloss.Style) string {
	if width <= 0 {
		return ""
	}
	fillWidth := 0
	if used > 0 && contextWindow > 0 {
		ratio := min(1, float64(used)/float64(contextWindow))
		fillWidth = min(width, max(1, int(math.Ceil(ratio*float64(width)))))
	}
	return fill.Render(strings.Repeat(headerDiag, fillWidth)) +
		track.Render(strings.Repeat(headerDiag, width-fillWidth))
}

var pseudoVersionPattern = regexp.MustCompile(`^(.*?)(?:-0\.|\.0\.|-)\d{14}-([0-9a-f]+)$`)

func shortVersion(value string) string {
	base, metadata, hasMetadata := strings.Cut(value, "+")
	parts := pseudoVersionPattern.FindStringSubmatch(base)
	if parts == nil {
		return value
	}
	short := parts[1] + "-" + parts[2]
	if hasMetadata {
		return short + "+" + metadata
	}
	return short
}

type header struct {
	// cached logo and compact logo
	logo        string
	compactLogo string

	com     *common.Common
	width   int
	compact bool
	clock   time.Time
}

type headerClockMsg time.Time

func headerClockTick() tea.Cmd {
	now := time.Now()
	return tea.Tick(now.Truncate(time.Minute).Add(time.Minute).Sub(now), func(t time.Time) tea.Msg {
		return headerClockMsg(t)
	})
}

// newHeader creates a new header model.
func newHeader(com *common.Common) *header {
	h := &header{
		com:   com,
		clock: time.Now(),
	}
	h.refresh()
	return h
}

// refresh rebuilds cached logo strings using the current styles. Call
// after the theme changes.
func (h *header) refresh() {
	t := h.com.Styles
	isHyper := h.com.IsHyper()
	charm := "Charm™"
	name := "CRUSH"
	if isHyper {
		name = "HYPERCRUSH"
	}
	h.compactLogo = t.Header.Charm.Render(charm) + " " +
		styles.ApplyBoldForegroundGrad(t.Header.LogoGradCanvas, name, t.Header.LogoGradFromColor, t.Header.LogoGradToColor) + " " +
		t.Header.WorkingDir.Render(shortVersion(version.Version)) + " "
	// Force drawHeader to re-render the wide logo on the next frame.
	h.width = 0
	h.logo = ""
}

// drawHeader draws the header for the given session. lspErrorCount comes
// from the UI's memoized LSP state: drawing runs on every frame and must not
// probe the workspace (a synchronous HTTP round-trip in client/server mode).
// detailsToggle shows the keystroke that opens the details panel; views
// without that panel leave it out.
func (h *header) drawHeader(
	scr uv.Screen,
	area uv.Rectangle,
	session *session.Session,
	compact bool,
	detailsOpen bool,
	detailsToggle bool,
	width int,
	lspErrorCount int,
	hyperCredits *int,
	usageMeters []usage.Meter,
	gitBranch string,
	runningSubAgents int,
	backgroundJobs int,
	contextWindow int64,
) {
	t := h.com.Styles
	if width != h.width || compact != h.compact {
		h.logo = renderLogo(h.com.Styles, compact, h.com.IsHyper(), width)
	}

	h.width = width
	h.compact = compact

	if !compact || session == nil {
		uv.NewStyledString(h.logo).Draw(scr, area)
		return
	}

	if session.ID == "" {
		return
	}

	var b strings.Builder
	b.WriteString(h.compactLogo)

	clock := ""
	clockWidth := 0
	if !h.clock.IsZero() {
		stamp := h.clock.Local().Format("2006-01-02T15:04")
		if width >= leftPadding+rightPadding+lipgloss.Width(h.compactLogo)+minHeaderDiags+diagToDetailsSpacing+len(stamp)+1 {
			clock = " " + t.Header.WorkingDir.Render(stamp)
			clockWidth = lipgloss.Width(clock)
		}
	}

	availDetailWidth := width - clockWidth - leftPadding - rightPadding - lipgloss.Width(b.String()) - minHeaderDiags - diagToDetailsSpacing
	details := renderHeaderDetails(
		h.com,
		session,
		lspErrorCount,
		detailsOpen,
		detailsToggle,
		availDetailWidth,
		hyperCredits,
		usageMeters,
		gitBranch,
		runningSubAgents,
		backgroundJobs,
		contextWindow,
	)

	remainingWidth := width - clockWidth -
		lipgloss.Width(b.String()) -
		lipgloss.Width(details) -
		leftPadding -
		rightPadding -
		diagToDetailsSpacing

	if remainingWidth > 0 {
		diagCount := max(minHeaderDiags, remainingWidth)
		b.WriteString(renderHeaderDiagonals(
			diagCount,
			session.CompletionTokens+session.PromptTokens,
			contextWindow,
			t.Header.Diagonals,
			t.Header.DiagonalsTrack,
		))
		b.WriteString(" ")
	}

	b.WriteString(details)
	if clockWidth > 0 {
		b.WriteString(strings.Repeat(" ", max(0, width-leftPadding-rightPadding-clockWidth-lipgloss.Width(b.String()))))
		b.WriteString(clock)
	}

	view := uv.NewStyledString(
		t.Header.Wrapper.Padding(0, rightPadding, 0, leftPadding).Render(b.String()),
	)
	view.Draw(scr, area)
	if area.Empty() {
		return
	}
	background := t.Header.Wrapper.GetBackground()
	if background != (lipgloss.NoColor{}) {
		for column := area.Min.X; column < area.Max.X; column++ {
			cell := scr.CellAt(column, area.Min.Y)
			if cell == nil || cell.IsZero() {
				scr.SetCell(column, area.Min.Y, &uv.Cell{Content: " ", Width: 1, Style: uv.Style{Bg: background}})
			} else if cell.Style.Bg == nil {
				filled := *cell
				filled.Style.Bg = background
				scr.SetCell(column, area.Min.Y, &filled)
			}
			if cell != nil {
				column += max(0, cell.Width-1)
			}
		}
	}
}

// renderHeaderDetails renders the details section of the header.
func renderHeaderDetails(
	com *common.Common,
	session *session.Session,
	lspErrorCount int,
	detailsOpen bool,
	detailsToggle bool,
	availWidth int,
	hyperCredits *int,
	usageMeters []usage.Meter,
	gitBranch string,
	runningSubAgents int,
	backgroundJobs int,
	contextWindow int64,
) string {
	t := com.Styles

	var parts []string

	// Subagents work out of sight in compact mode, so the header carries
	// a live count of how many are still going.
	if runningSubAgents > 0 {
		parts = append(parts, t.Header.Percentage.Render(fmt.Sprintf(
			"%s %d", subAgentSpinner(time.Now()), runningSubAgents,
		)))
	}

	if backgroundJobs > 0 {
		parts = append(parts, t.Header.Percentage.Render(backgroundJobsLabel(backgroundJobs)))
	}

	if lspErrorCount > 0 {
		parts = append(parts, t.LSP.ErrorDiagnostic.Render(fmt.Sprintf("%s%d", nerdfont.Glyph(styles.LSPErrorIcon, "E"), lspErrorCount)))
	}

	// The window of the current session's model, which may not be the default.
	if contextWindow > 0 {
		percentage := (float64(session.CompletionTokens+session.PromptTokens) / float64(contextWindow)) * 100
		percentageText := fmt.Sprintf("%d%%", int(percentage))
		if session.EstimatedUsage {
			percentageText = "~" + percentageText
		}
		formattedPercentage := t.Header.Percentage.Render(percentageText)
		parts = append(parts, formattedPercentage)
	}

	if com.IsHyper() && hyperCredits != nil {
		hc := t.Header.HypercreditIcon.Render(styles.HypercreditIcon) + " " + t.Header.Percentage.Render(common.FormatCredits(*hyperCredits))
		parts = append(parts, hc)
	}

	// Show the meters the model in use draws from by tag and share used.
	if len(usageMeters) > 0 {
		segments := make([]string, 0, len(usageMeters))
		for _, meter := range usageMeters {
			if meter.IsFraction() {
				segments = append(segments, fmt.Sprintf("%s %d%%", meter.Tag(), meter.PercentUsed()))
			} else {
				// An amount rather than a share, such as a credit balance.
				segments = append(segments, fmt.Sprintf("%s %g", meter.Tag(), meter.Left))
			}
		}
		quota := t.Header.HypercreditIcon.Render(styles.HypercreditIcon) + " " +
			t.Header.Percentage.Render(strings.Join(segments, " · "))
		parts = append(parts, quota)
	}

	keystrokeLabel := keyhint.Label(detailsKey)
	switch {
	case !detailsToggle:
	case detailsOpen:
		parts = append(parts, t.Header.Keystroke.Render(keystrokeLabel)+t.Header.KeystrokeTip.Render(" close"))
	default:
		parts = append(parts, t.Header.Keystroke.Render(keystrokeLabel)+t.Header.KeystrokeTip.Render(" open "))
	}

	dot := t.Header.Separator.Render(" • ")
	metadata := strings.Join(parts, dot)
	metadata = dot + metadata

	const dirTrimLimit = 4
	workingDir := com.Workspace.WorkingDir()
	cwd := t.Header.WorkingDir.Render(fsext.DirTrim(fsext.PrettyPath(workingDir), dirTrimLimit))

	if gitBranch != "" {
		// Reserve space for the separator between branch and path and
		// at least some of the path.
		branchSep := " "
		metadataWidth := lipgloss.Width(metadata)
		maxBranchWidth := max(0, availWidth-metadataWidth-lipgloss.Width(cwd)-lipgloss.Width(branchSep))
		if maxBranchWidth > 0 {
			truncBranch := ansi.Truncate(gitBranch, maxBranchWidth, "…")
			cwd = t.Header.GitBranch.Render(truncBranch) + branchSep + cwd
		}
	}

	result := cwd + metadata
	return ansi.Truncate(result, max(0, availWidth), "…")
}

// backgroundJobsLabel counts background jobs, as in "1 job" or "3 jobs".
func backgroundJobsLabel(n int) string {
	if n == 1 {
		return "1 job"
	}
	return fmt.Sprintf("%d jobs", n)
}
