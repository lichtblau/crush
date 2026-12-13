package model

import (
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
	return chat.NewEditToolMessageItem(
		sty,
		message.ToolCall{
			ID:       "conversation-edit",
			Name:     "edit",
			Input:    `{"file_path":"/tmp/conversation-details.txt","old_string":"old","new_string":"new"}`,
			Finished: true,
		},
		&message.ToolResult{
			ToolCallID: "conversation-edit",
			Content:    "conversation edit result",
			Metadata:   `{"additions":1,"removals":1,"old_content":"old conversation detail","new_content":"conversation diff detail marker"}`,
		},
		false,
	)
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

	require.Contains(t, ansi.Strip(assistant.Render(100)), "key reasoning detail marker")
	require.Contains(t, ansi.Strip(edit.Render(100)), "conversation diff detail marker")

	toggle := tea.KeyPressMsg{Code: 'd', Mod: tea.ModAlt}
	u.handleKeyPressMsg(toggle)
	require.True(t, u.chat.detailsHidden)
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
	require.False(t, u.chat.detailsHidden)
	require.Contains(t, ansi.Strip(assistant.Render(100)), "key reasoning detail marker")
	require.Contains(t, ansi.Strip(edit.Render(100)), "conversation diff detail marker")
	require.Contains(t, ansi.Strip(appended.Render(100)), "appended reasoning detail marker")

	u.handleKeyPressMsg(toggle)
	replacement := conversationDetailsAssistant(u.com.Styles, "details-replacement", "replacement reasoning detail marker", "replacement response marker")
	u.chat.SetMessages(replacement)
	require.NotContains(t, ansi.Strip(replacement.Render(100)), "replacement reasoning detail marker")
	u.handleKeyPressMsg(toggle)
	require.Contains(t, ansi.Strip(replacement.Render(100)), "replacement reasoning detail marker")

	var shortHelp []string
	for _, binding := range u.ShortHelp() {
		shortHelp = append(shortHelp, binding.Help().Desc)
	}
	require.Contains(t, shortHelp, "toggle chat details")

	var fullHelp []string
	for _, row := range u.FullHelp() {
		for _, binding := range row {
			fullHelp = append(fullHelp, binding.Help().Desc)
		}
	}
	require.Contains(t, fullHelp, "toggle chat details")
}
