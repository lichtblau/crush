package model

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/textarea"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/attachments"
	"github.com/charmbracelet/crush/internal/ui/chat"
	"github.com/charmbracelet/crush/internal/ui/common"
	"github.com/charmbracelet/crush/internal/ui/dialog"
	uv "github.com/charmbracelet/ultraviolet"
)

// testMessageItem is a minimal chat item used to populate the chat list
// without pulling in full message rendering machinery.
type testMessageItem struct {
	id   string
	text string
}

func (m testMessageItem) ID() string           { return m.id }
func (m testMessageItem) Render(int) string    { return m.text }
func (m testMessageItem) RawRender(int) string { return m.text }
func (m testMessageItem) Version() uint64      { return 0 }

var _ chat.MessageItem = testMessageItem{}

// mutableMessageItem is a test message item whose rendered height can grow
// over time, simulating streaming content that increases the item's height.
type mutableMessageItem struct {
	id      string
	lines   int
	version uint64
}

func (m *mutableMessageItem) ID() string { return m.id }
func (m *mutableMessageItem) Render(width int) string {
	lines := make([]string, m.lines)
	for i := range lines {
		lines[i] = "line"
	}
	return strings.Join(lines, "\n")
}
func (m *mutableMessageItem) RawRender(width int) string { return m.Render(width) }
func (m *mutableMessageItem) Version() uint64            { return m.version }

var _ chat.MessageItem = (*mutableMessageItem)(nil)

// newTestUI builds a focused uiChat model with dynamic textarea sizing enabled.
// It intentionally keeps dependencies minimal so layout behavior can be tested
// in isolation.
func newTestUI() *UI {
	com := common.DefaultCommon(nil)

	ta := textarea.New()
	ta.SetStyles(com.Styles.Editor.Textarea)
	ta.ShowLineNumbers = false
	ta.CharLimit = -1
	ta.SetVirtualCursor(false)
	ta.DynamicHeight = true
	ta.MinHeight = TextareaMinHeight
	ta.MaxHeight = TextareaMaxHeight
	ta.Focus()

	u := &UI{
		com:      com,
		header:   newHeader(com),
		status:   NewStatus(com, nil),
		chat:     NewChat(com, config.ScrollbarDefault),
		textarea: ta,
		dialog:   dialog.NewOverlay(),
		state:    uiChat,
		focus:    uiFocusEditor,
		width:    140,
		height:   45,
	}

	return u
}

func TestTurboBlueComposerPaintsBlack(t *testing.T) {
	t.Parallel()
	u := newTestUI()
	u.attachments = attachments.New(nil, attachments.Keymap{})
	u.textarea.SetWidth(30)
	u.textarea.SetValue("hello")
	for _, focused := range []bool{true, false} {
		if !focused {
			u.textarea.Blur()
		}
		screen := uv.NewScreenBuffer(40, 5)
		u.drawComposer(screen, uv.Rect(1, 0, 31, 5), 30)
		for row := 1; row < 5; row++ {
			for _, column := range []int{0, 1, 30, 39} {
				cell := screen.CellAt(column, row)
				if cell == nil || cell.Style.Bg == nil {
					t.Fatalf("missing composer background at (%d,%d), focused=%t", column, row, focused)
				}
				red, green, blue, _ := cell.Style.Bg.RGBA()
				if red|green|blue != 0 {
					t.Fatalf("expected a black composer background at (%d,%d), focused=%t", column, row, focused)
				}
			}
		}
	}
}

func TestChatHeaderStaysAboveSidebar(t *testing.T) {
	t.Parallel()
	u := newTestUI()
	wide := u.generateLayout(120, 40)
	u.isCompact = true
	compact := u.generateLayout(120, 40)
	if wide.header != compact.header || wide.header.Min.Y != 0 || wide.header.Dy() != 1 {
		t.Fatalf("expected the same first-row header, got %v and %v", wide.header, compact.header)
	}
	u.com.Workspace = &testWorkspace{cfg: &config.Config{Options: &config.Options{}}}
	u.session = &session.Session{ID: "header-test"}
	screen := uv.NewScreenBuffer(120, 40)
	u.header.clock = time.Date(2026, 12, 13, 9, 41, 0, 0, time.Local)
	u.drawHeader(screen, wide.header)
	if !strings.Contains(screen.Render(), "2026-12-13T09:41") {
		t.Fatal("expected local ISO date and time in header")
	}
	if first := screen.CellAt(1, 0); first == nil || first.Content != "C" {
		t.Fatalf("expected the wordmark to start after one cell, got %v", first)
	}
	for _, column := range []int{0, 1, 119} {
		if cell := screen.CellAt(column, 0); cell == nil || cell.Style.Bg == nil {
			t.Fatalf("missing menu bar background at column %d", column)
		}
	}
	if wide.sidebar.Empty() || !compact.sidebar.Empty() || wide.sidebar.Min.Y < wide.header.Max.Y {
		t.Fatalf("expected sidebar below the header in wide mode only, got %v and %v", wide.sidebar, compact.sidebar)
	}
}

func TestTurboBlueSidebarPaintsLightSurface(t *testing.T) {
	t.Parallel()
	u := newTestUI()
	u.session = &session.Session{ID: "sidebar-test"}
	u.sidebarContent = u.com.Styles.Header.Diagonals.Render("A") + "\n" + common.SidebarSection(u.com.Styles, "LSPs", 8)
	u.sidebarContentWidth = 8
	u.sidebarContentHeight = 2
	u.sidebarTotalLines = 2
	screen := uv.NewScreenBuffer(10, 4)
	u.drawSidebar(screen, screen.Bounds())
	surface := u.com.Styles.Sidebar.Surface
	if cell := screen.CellAt(1, 1); cell.Content != "A" || cell.Style.Fg != surface.GetForeground() {
		t.Fatalf("expected dark text on the light sidebar, got %v", cell)
	}
	if title, rule := screen.CellAt(1, 2), screen.CellAt(6, 2); title.Style.Fg == rule.Style.Fg || title.Style.Fg == surface.GetForeground() || rule.Style.Fg == surface.GetForeground() {
		t.Fatalf("expected distinct sidebar title and divider colors, got %v and %v", title, rule)
	}
	if cell := screen.CellAt(9, 3); cell.Style.Bg != surface.GetBackground() {
		t.Fatalf("expected sidebar fill to extend through empty space, got %v", cell)
	}
}

func TestGenerateLayout_HelpAndSidebarDoNotOverlap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fullHelp bool
	}{
		{name: "short help", fullHelp: false},
		{name: "full help", fullHelp: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := newTestUI()
			u.com.Workspace = &testWorkspace{}
			u.attachments = attachments.New(nil, attachments.Keymap{})
			if tt.fullHelp {
				u.status.ToggleHelp()
			}
			l := u.generateLayout(120, 40)
			if l.status.Min.X != l.area.Min.X || l.status.Max.X != l.area.Max.X || l.sidebar.Max.Y > l.status.Min.Y {
				t.Fatalf("expected a full-width status bar below the sidebar, got %v and %v", l.status, l.sidebar)
			}
			if l.sidebar.Max.Y != l.editor.Min.Y+1 {
				t.Fatalf("sidebar ends at row %d, want it above the prompt at %d", l.sidebar.Max.Y, l.editor.Min.Y+1)
			}
		})
	}
}

func TestUpdateLayoutAndSize_EditorGrowthShrinksChat(t *testing.T) {
	t.Parallel()

	// Baseline layout at min textarea height.
	u := newTestUI()
	u.updateLayoutAndSize()

	initialEditorHeight := u.layout.editor.Dy()
	initialChatHeight := u.layout.main.Dy()

	// Increase textarea content enough to trigger growth, then run the
	// same resize hook used in the real update path.
	prevHeight := u.textarea.Height()
	u.textarea.SetValue(strings.Repeat("line\n", 8))
	u.textarea.MoveToEnd()
	_ = u.handleTextareaHeightChange(prevHeight)

	if got := u.layout.editor.Dy(); got <= initialEditorHeight {
		t.Fatalf("expected editor to grow: got %d, want > %d", got, initialEditorHeight)
	}

	if got := u.layout.main.Dy(); got >= initialChatHeight {
		t.Fatalf("expected chat to shrink: got %d, want < %d", got, initialChatHeight)
	}
}

func TestHandleTextareaHeightChange_FollowModeStaysAtBottom(t *testing.T) {
	t.Parallel()

	// Use enough messages to make the chat scrollable so AtBottom/Follow
	// assertions are meaningful.
	u := newTestUI()

	msgs := make([]chat.MessageItem, 0, 60)
	for i := range 60 {
		msgs = append(msgs, testMessageItem{
			id:   "m-" + strconv.Itoa(i),
			text: "message " + strconv.Itoa(i),
		})
	}
	u.chat.SetMessages(msgs...)
	u.updateLayoutAndSize()

	// Enter follow mode and verify we're anchored at the bottom first.
	u.chat.ScrollToBottom()
	if !u.chat.AtBottom() {
		t.Fatal("expected chat to start at bottom")
	}

	// Grow the editor; follow mode should keep the chat pinned to the end
	// even as the chat viewport shrinks.
	prevHeight := u.textarea.Height()
	u.textarea.SetValue(strings.Repeat("line\n", 10))
	u.textarea.MoveToEnd()
	_ = u.handleTextareaHeightChange(prevHeight)

	if !u.chat.Follow() {
		t.Fatal("expected follow mode to remain enabled")
	}
	if !u.chat.AtBottom() {
		t.Fatal("expected chat to remain at bottom after editor resize in follow mode")
	}
}

func TestScrollByDown_EnablesFollowAtBottom(t *testing.T) {
	t.Parallel()

	// Use enough messages to make the chat scrollable so AtBottom/Follow
	// assertions are meaningful.
	u := newTestUI()

	msgs := make([]chat.MessageItem, 0, 60)
	for i := range 60 {
		msgs = append(msgs, testMessageItem{
			id:   "m-" + strconv.Itoa(i),
			text: "message " + strconv.Itoa(i),
		})
	}
	u.chat.SetMessages(msgs...)
	u.updateLayoutAndSize()

	// Start at the top with follow disabled, simulating a user that
	// scrolled up to read earlier messages.
	u.chat.ScrollToTop()
	if u.chat.Follow() {
		t.Fatal("expected follow mode to be disabled after scrolling to top")
	}

	// Scroll down in small increments (like mouse wheel ticks) until we
	// reach the bottom. Follow mode should re-enable once the bottom is
	// reached so the view sticks to new content.
	for range 200 {
		if u.chat.AtBottom() {
			break
		}
		u.chat.ScrollBy(3)
	}

	if !u.chat.AtBottom() {
		t.Fatal("expected chat to be at bottom after scrolling down")
	}
	if !u.chat.Follow() {
		t.Fatal("expected follow mode to be enabled after scrolling to bottom")
	}
}

func TestFollowStaysAtBottomWhenContentGrows(t *testing.T) {
	t.Parallel()

	u := newTestUI()

	// Create enough static messages to make the chat scrollable, plus one
	// mutable item at the end that will grow (simulating streaming).
	msgs := make([]chat.MessageItem, 0, 60)
	for i := range 59 {
		msgs = append(msgs, testMessageItem{
			id:   "m-" + strconv.Itoa(i),
			text: "message " + strconv.Itoa(i),
		})
	}
	streaming := &mutableMessageItem{id: "streaming", lines: 1, version: 1}
	msgs = append(msgs, streaming)
	u.chat.SetMessages(msgs...)
	u.updateLayoutAndSize()

	// Start at the bottom in follow mode.
	u.chat.ScrollToBottom()
	if !u.chat.AtBottom() {
		t.Fatal("expected chat to start at bottom")
	}

	// Simulate streaming: grow the last item's height.
	streaming.lines = 20
	streaming.version++

	// Trigger a draw (which renders the list and updates cached heights).
	// The follow re-anchor in Draw should keep us pinned to the bottom.
	scr := uv.NewScreenBuffer(u.width, u.height)
	u.chat.Draw(scr, u.layout.main)

	if !u.chat.AtBottom() {
		t.Fatal("expected chat to remain at bottom after streaming content grew while following")
	}
}

func TestAutoExpandPillsIfReasonable(t *testing.T) {
	t.Parallel()

	t.Run("expands when terminal is tall enough and todos exist", func(t *testing.T) {
		t.Parallel()

		u := newTestUI()
		u.height = 50
		u.session = &session.Session{ID: "s1", Todos: []session.Todo{
			{Status: session.TodoStatusInProgress, Content: "do work"},
			{Status: session.TodoStatusPending, Content: "do more"},
		}}

		u.autoExpandPillsIfReasonable()

		if !u.pillsExpanded {
			t.Fatal("expected pillsExpanded to be true")
		}
		if u.focusedPillSection != pillSectionTodos {
			t.Fatalf("expected focusedPillSection to be pillSectionTodos, got %d", u.focusedPillSection)
		}
	})

	t.Run("does not expand when terminal is too short", func(t *testing.T) {
		t.Parallel()

		u := newTestUI()
		u.height = 30
		u.session = &session.Session{ID: "s1", Todos: []session.Todo{
			{Status: session.TodoStatusInProgress, Content: "do work"},
		}}

		u.autoExpandPillsIfReasonable()

		if u.pillsExpanded {
			t.Fatal("expected pillsExpanded to be false when terminal height is below threshold")
		}
	})

	t.Run("does not expand when all todos are completed", func(t *testing.T) {
		t.Parallel()

		u := newTestUI()
		u.height = 50
		u.session = &session.Session{ID: "s1", Todos: []session.Todo{
			{Status: session.TodoStatusCompleted, Content: "done"},
		}}

		u.autoExpandPillsIfReasonable()

		if u.pillsExpanded {
			t.Fatal("expected pillsExpanded to be false when all todos are completed")
		}
	})

	t.Run("does not expand when already expanded", func(t *testing.T) {
		t.Parallel()

		u := newTestUI()
		u.height = 50
		u.pillsExpanded = true
		u.session = &session.Session{ID: "s1", Todos: []session.Todo{
			{Status: session.TodoStatusInProgress, Content: "do work"},
		}}
		u.updateLayoutAndSize()

		u.autoExpandPillsIfReasonable()

		if !u.pillsExpanded {
			t.Fatal("expected pillsExpanded to stay true")
		}
	})

	t.Run("expands for prompt queue when no todos", func(t *testing.T) {
		t.Parallel()

		u := newTestUI()
		u.height = 50
		u.session = &session.Session{ID: "s1", Todos: []session.Todo{}}
		u.promptQueue.SetFetched([]string{"a", "b"})

		u.autoExpandPillsIfReasonable()

		if !u.pillsExpanded {
			t.Fatal("expected pillsExpanded to be true for prompt queue")
		}
		if u.focusedPillSection != pillSectionQueue {
			t.Fatalf("expected focusedPillSection to be pillSectionQueue, got %d", u.focusedPillSection)
		}
	})

	t.Run("does not expand when no session", func(t *testing.T) {
		t.Parallel()

		u := newTestUI()
		u.height = 50
		u.session = nil

		u.autoExpandPillsIfReasonable()

		if u.pillsExpanded {
			t.Fatal("expected pillsExpanded to be false when there is no session")
		}
	})
}
