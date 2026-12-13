package model

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/charmbracelet/crush/internal/message"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/attachments"
	"github.com/charmbracelet/crush/internal/ui/chat"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func conversationDetailsAssistant(sty *styles.Styles, id, reasoning, content string) chat.MessageItem {
	return chat.NewAssistantMessageItem(sty, &message.Message{
		ID:   id,
		Role: message.Assistant,
		Parts: []message.ContentPart{
			message.ReasoningContent{Thinking: reasoning},
			message.TextContent{Text: content},
			message.Finish{Reason: message.FinishReasonEndTurn},
		},
	})
}

func conversationDetailsEdit(sty *styles.Styles) chat.ToolMessageItem {
	return conversationDetailsEditWithID(sty, "conversation-edit")
}

func conversationDetailsEditWithID(sty *styles.Styles, id string) chat.ToolMessageItem {
	return chat.NewEditToolMessageItem(
		sty,
		message.ToolCall{
			ID:       id,
			Name:     "edit",
			Input:    `{"file_path":"/tmp/conversation-details.txt","old_string":"old","new_string":"new"}`,
			Finished: true,
		},
		&message.ToolResult{
			ToolCallID: id,
			Content:    "conversation edit result",
			Metadata:   `{"additions":1,"removals":1,"old_content":"old conversation detail","new_content":"conversation diff detail marker"}`,
		},
		false,
	)
}

func visibleConversation(chatView *Chat) string {
	var rendered strings.Builder
	for i := range chatView.Len() {
		if item := chatView.MessageItemAt(i); item != nil {
			rendered.WriteString(item.Render(100))
			rendered.WriteByte('\n')
		}
	}
	return ansi.Strip(rendered.String())
}

func TestConversationDetailsKeyBinding(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.keyMap = DefaultKeyMap()
	u.session = &session.Session{ID: "details-session"}
	u.com.Workspace = &testWorkspace{cfg: &config.Config{
		Providers: csync.NewMap[string, config.ProviderConfig](),
	}}
	u.attachments = attachments.New(nil, attachments.Keymap{})

	assistant := conversationDetailsAssistant(u.com.Styles, "details-assistant", "key reasoning detail marker", "key assistant response marker")
	edit := conversationDetailsEdit(u.com.Styles)
	user := chat.NewUserMessageItem(u.com.Styles, &message.Message{
		ID:    "details-user",
		Role:  message.User,
		Parts: []message.ContentPart{message.TextContent{Text: "key user request marker"}},
	}, nil)
	u.chat.SetMessages(user, assistant, edit)

	require.Equal(t, ConversationDetailFull, u.chat.detailLevel)
	require.Contains(t, ansi.Strip(assistant.Render(100)), "key reasoning detail marker")
	require.Contains(t, ansi.Strip(edit.Render(100)), "conversation diff detail marker")

	toggle := tea.KeyPressMsg{Code: 'd', Mod: tea.ModAlt}
	u.handleKeyPressMsg(toggle)
	require.Equal(t, ConversationDetailCompact, u.chat.detailLevel)
	require.NotContains(t, ansi.Strip(assistant.Render(100)), "key reasoning detail marker")
	require.Contains(t, ansi.Strip(assistant.Render(100)), "key assistant response marker")
	require.Contains(t, ansi.Strip(user.Render(100)), "key user request marker")
	require.NotContains(t, ansi.Strip(edit.Render(100)), "conversation diff detail marker")
	require.Contains(t, ansi.Strip(edit.Render(100)), "Edit")

	appended := conversationDetailsAssistant(u.com.Styles, "details-appended", "appended reasoning detail marker", "appended response marker")
	u.chat.AppendMessages(appended)
	require.NotContains(t, ansi.Strip(appended.Render(100)), "appended reasoning detail marker")
	require.Contains(t, ansi.Strip(appended.Render(100)), "appended response marker")

	u.handleKeyPressMsg(toggle)
	require.Equal(t, ConversationDetailMinimal, u.chat.detailLevel)
	require.Len(t, u.chat.Messages(), 4)
	require.Equal(t, 3, u.chat.Len())
	require.Same(t, edit, u.chat.MessageItem(edit.ID()))
	minimal := visibleConversation(u.chat)
	require.NotContains(t, minimal, "Edit")
	require.NotContains(t, minimal, "conversation diff detail marker")
	require.Contains(t, minimal, "key user request marker")
	require.Contains(t, minimal, "key assistant response marker")
	require.Contains(t, minimal, "appended response marker")

	lateEdit := conversationDetailsEditWithID(u.com.Styles, "late-edit")
	u.chat.AppendMessages(lateEdit)
	require.Len(t, u.chat.Messages(), 5)
	require.Equal(t, 3, u.chat.Len())
	require.Same(t, lateEdit, u.chat.MessageItem(lateEdit.ID()))
	require.NotContains(t, visibleConversation(u.chat), "conversation diff detail marker")
	u.chat.MessageItem(lateEdit.ID()).(chat.ToolMessageItem).SetResult(&message.ToolResult{
		ToolCallID: lateEdit.ID(),
		Content:    "updated while hidden",
		Metadata:   `{"additions":1,"removals":0,"old_content":"old","new_content":"late hidden update marker"}`,
	})

	u.handleKeyPressMsg(toggle)
	require.Equal(t, ConversationDetailFull, u.chat.detailLevel)
	require.Equal(t, 5, u.chat.Len())
	require.Contains(t, ansi.Strip(assistant.Render(100)), "key reasoning detail marker")
	require.Contains(t, ansi.Strip(edit.Render(100)), "conversation diff detail marker")
	require.Contains(t, ansi.Strip(appended.Render(100)), "appended reasoning detail marker")
	full := visibleConversation(u.chat)
	require.Contains(t, full, "Edit")
	require.Contains(t, full, "late hidden update marker")

	u.handleKeyPressMsg(toggle)
	replacement := conversationDetailsAssistant(u.com.Styles, "details-replacement", "replacement reasoning detail marker", "replacement response marker")
	u.chat.SetMessages(replacement)
	require.NotContains(t, ansi.Strip(replacement.Render(100)), "replacement reasoning detail marker")
	u.handleKeyPressMsg(toggle)
	require.Equal(t, ConversationDetailMinimal, u.chat.detailLevel)
	require.NotContains(t, ansi.Strip(replacement.Render(100)), "replacement reasoning detail marker")
	u.handleKeyPressMsg(toggle)
	require.Equal(t, ConversationDetailFull, u.chat.detailLevel)
	require.Contains(t, ansi.Strip(replacement.Render(100)), "replacement reasoning detail marker")

	var shortHelp []string
	for _, binding := range u.ShortHelp() {
		shortHelp = append(shortHelp, binding.Help().Desc)
	}
	require.Contains(t, shortHelp, "cycle chat details")

	var fullHelp []string
	for _, row := range u.FullHelp() {
		for _, binding := range row {
			fullHelp = append(fullHelp, binding.Help().Desc)
		}
	}
	require.Contains(t, fullHelp, "cycle chat details")
}

func TestMinimalConversationDetailsUpdatesHiddenTools(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	assistant := conversationDetailsAssistant(u.com.Styles, "assistant", "reasoning", "response")
	kept := conversationDetailsEditWithID(u.com.Styles, "kept")
	kept.SetMessageID("assistant")
	stale := conversationDetailsEditWithID(u.com.Styles, "stale")
	stale.SetMessageID("assistant")
	u.chat.SetMessages(assistant, kept, stale)
	u.chat.CycleConversationDetails()
	u.chat.CycleConversationDetails()

	require.Equal(t, ConversationDetailMinimal, u.chat.detailLevel)
	require.Equal(t, 1, u.chat.Len())
	require.Same(t, stale, u.chat.MessageItem("stale"))
	u.chat.RemoveStaleToolCalls("assistant", []message.ToolCall{kept.ToolCall()})
	require.Nil(t, u.chat.MessageItem("stale"))
	require.Same(t, kept, u.chat.MessageItem("kept"))
	require.Len(t, u.chat.Messages(), 2)
	require.Equal(t, 1, u.chat.Len())

	u.chat.CycleConversationDetails()
	require.Equal(t, ConversationDetailFull, u.chat.detailLevel)
	require.Equal(t, 2, u.chat.Len())
	require.Contains(t, visibleConversation(u.chat), "conversation diff detail marker")
}

func TestConversationDetailCycleRestoresSelection(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	first := conversationDetailsAssistant(u.com.Styles, "first", "first reasoning", "first response")
	tool := conversationDetailsEdit(u.com.Styles)
	last := conversationDetailsAssistant(u.com.Styles, "last", "last reasoning", "last response")
	u.chat.SetMessages(first, tool, last)

	u.chat.SetSelected(2)
	u.chat.CycleConversationDetails()
	require.Equal(t, 2, u.chat.Selected())
	u.chat.CycleConversationDetails()
	require.Equal(t, 1, u.chat.Selected())
	require.Same(t, last, u.chat.MessageItemAt(u.chat.Selected()))
	u.chat.CycleConversationDetails()
	require.Equal(t, 2, u.chat.Selected())
	require.Same(t, last, u.chat.MessageItemAt(u.chat.Selected()))

	u.chat.SetSelected(1)
	u.chat.CycleConversationDetails()
	require.Equal(t, 1, u.chat.Selected())
	u.chat.CycleConversationDetails()
	require.Equal(t, -1, u.chat.Selected())
}
