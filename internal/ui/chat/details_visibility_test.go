package chat

import (
	"testing"

	"github.com/charmbracelet/crush/internal/message"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

type detailsSetter interface {
	SetDetailsVisible(bool)
}

func detailsTestAssistant(id, reasoning, content string) *AssistantMessageItem {
	sty := styles.CharmtonePantera()
	msg := &message.Message{
		ID:   id,
		Role: message.Assistant,
		Parts: []message.ContentPart{
			message.ReasoningContent{Thinking: reasoning},
			message.TextContent{Text: content},
			message.Finish{Reason: message.FinishReasonEndTurn},
		},
	}
	return NewAssistantMessageItem(&sty, msg).(*AssistantMessageItem)
}

func TestAssistantDetailsVisibilityRestoresExpansion(t *testing.T) {
	t.Parallel()

	item := detailsTestAssistant("assistant-details", "reasoning detail marker", "assistant response marker")
	require.True(t, item.ToggleExpanded())
	require.Contains(t, ansi.Strip(item.Render(100)), "reasoning detail marker")

	item.SetDetailsVisible(false)
	hidden := ansi.Strip(item.Render(100))
	require.NotContains(t, hidden, "reasoning detail marker")
	require.Contains(t, hidden, "assistant response marker")

	item.SetDetailsVisible(true)
	visible := ansi.Strip(item.Render(100))
	require.Contains(t, visible, "reasoning detail marker")
	require.Contains(t, visible, "assistant response marker")
	require.False(t, item.ToggleExpanded())
}

func TestToolDetailsVisibilityRetainsHeaderAndExpansion(t *testing.T) {
	t.Parallel()

	sty := styles.CharmtonePantera()
	item := NewEditToolMessageItem(
		&sty,
		message.ToolCall{
			ID:       "edit-details",
			Name:     "edit",
			Input:    `{"file_path":"/tmp/details.txt","old_string":"old","new_string":"new"}`,
			Finished: true,
		},
		&message.ToolResult{
			ToolCallID: "edit-details",
			Content:    "edit completed",
			Metadata:   `{"additions":1,"removals":1,"old_content":"old detail marker","new_content":"replacement detail marker"}`,
		},
		false,
	)
	expandable, ok := any(item).(Expandable)
	require.True(t, ok)
	setter, ok := any(item).(detailsSetter)
	require.True(t, ok)
	require.True(t, expandable.ToggleExpanded())
	require.Contains(t, ansi.Strip(item.Render(100)), "replacement detail marker")

	setter.SetDetailsVisible(false)
	hidden := ansi.Strip(item.Render(100))
	require.NotContains(t, hidden, "replacement detail marker")
	require.NotContains(t, hidden, "edit completed")
	require.Contains(t, hidden, "Edit")
	require.Contains(t, hidden, "/tmp/details.txt")

	setter.SetDetailsVisible(true)
	require.Contains(t, ansi.Strip(item.Render(100)), "replacement detail marker")
	require.False(t, expandable.ToggleExpanded())
}

func TestAgentDetailsVisibilityHidesNestedActivity(t *testing.T) {
	t.Parallel()

	sty := styles.CharmtonePantera()
	item := NewAgentToolMessageItem(
		&sty,
		message.ToolCall{
			ID:       "agent-details",
			Name:     "agent",
			Input:    `{"prompt":"parent prompt detail marker"}`,
			Finished: true,
		},
		&message.ToolResult{ToolCallID: "agent-details", Content: "parent result detail marker"},
		false,
	)
	nested := NewToolMessageItem(
		&sty,
		"nested-message",
		message.ToolCall{
			ID:       "nested-details",
			Name:     "view",
			Input:    `{"file_path":"/tmp/nested-details.go"}`,
			Finished: true,
		},
		&message.ToolResult{ToolCallID: "nested-details", Content: "nested result detail marker"},
		false,
		"/tmp",
	)
	item.AddNestedTool(nested)

	visible := ansi.Strip(item.Render(100))
	require.Contains(t, visible, "parent prompt detail marker")
	require.Contains(t, visible, "/tmp/nested-details.go")

	item.SetDetailsVisible(false)
	hidden := ansi.Strip(item.Render(100))
	require.Contains(t, hidden, "Agent")
	require.NotContains(t, hidden, "parent prompt detail marker")
	require.NotContains(t, hidden, "parent result detail marker")
	require.NotContains(t, hidden, "/tmp/nested-details.go")

	item.SetDetailsVisible(true)
	require.Contains(t, ansi.Strip(item.Render(100)), "/tmp/nested-details.go")
}

func TestReportAndShellDetailsVisibility(t *testing.T) {
	t.Parallel()

	sty := styles.CharmtonePantera()
	tests := []struct {
		name   string
		item   MessageItem
		header string
		body   string
	}{
		{
			name: "subagent report",
			item: NewSubAgentReportItem(&sty, message.SubAgentReport{
				Label:  "details-worker",
				Output: "subagent report detail marker",
			}),
			header: "details-worker",
			body:   "subagent report detail marker",
		},
		{
			name: "job report",
			item: NewJobReportItem(&sty, message.SubAgentReport{
				Job:    "job-details",
				Label:  "details-job",
				Output: "job report detail marker",
			}),
			header: "details-job",
			body:   "job report detail marker",
		},
		{
			name:   "shell output",
			item:   NewShellItem(&sty, "printf details", "shell output detail marker", 0),
			header: "printf details",
			body:   "shell output detail marker",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			setter, ok := test.item.(detailsSetter)
			require.True(t, ok)
			require.Contains(t, ansi.Strip(test.item.Render(100)), test.body)

			setter.SetDetailsVisible(false)
			hidden := ansi.Strip(test.item.Render(100))
			require.Contains(t, hidden, test.header)
			require.NotContains(t, hidden, test.body)

			setter.SetDetailsVisible(true)
			require.Contains(t, ansi.Strip(test.item.Render(100)), test.body)
		})
	}
}
