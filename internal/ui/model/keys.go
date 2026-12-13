package model

import "charm.land/bubbles/v2/key"

const detailsKey = "ctrl+c i"

type KeyMap struct {
	Editor struct {
		SendMessage key.Binding
		OpenEditor  key.Binding
		Newline     key.Binding
		AddImage    key.Binding
		PasteImage  key.Binding
		MentionFile key.Binding
		Commands    key.Binding

		// Attachments key maps
		AttachmentDeleteMode key.Binding
		Escape               key.Binding
		DeleteAllAttachments key.Binding

		// History navigation
		HistoryPrev key.Binding
		HistoryNext key.Binding

		// CopySelection copies the current textarea selection to the
		// clipboard.
		CopySelection key.Binding

		// CutSelection copies the current textarea selection to the
		// clipboard and deletes it from the textarea.
		CutSelection key.Binding

		// SelectAll selects all text in the textarea.
		SelectAll key.Binding

		// PasteText pastes clipboard text into the textarea, as an
		// alternative to bracketed paste.
		PasteText key.Binding
	}

	Chat struct {
		NewSession               key.Binding
		AddAttachment            key.Binding
		Cancel                   key.Binding
		Tab                      key.Binding
		Details                  key.Binding
		TogglePills              key.Binding
		ToggleSidebar            key.Binding
		CycleConversationDetails key.Binding
		PillLeft                 key.Binding
		PillRight                key.Binding
		Down                     key.Binding
		Up                       key.Binding
		UpDown                   key.Binding
		DownOneItem              key.Binding
		UpOneItem                key.Binding
		UpDownOneItem            key.Binding
		PageDown                 key.Binding
		PageUp                   key.Binding
		HalfPageDown             key.Binding
		HalfPageUp               key.Binding
		Home                     key.Binding
		End                      key.Binding
		EndFollow                key.Binding
		Copy                     key.Binding
		ClearHighlight           key.Binding
		Expand                   key.Binding
		ScrollLeft               key.Binding
		ScrollRight              key.Binding
		FocusSidebar             key.Binding
		FocusChat                key.Binding
	}

	Initialize struct {
		Yes,
		No,
		Enter,
		Switch key.Binding
	}

	// Global key maps
	Quit       key.Binding
	Help       key.Binding
	Commands   key.Binding
	Models     key.Binding
	Suspend    key.Binding
	Sessions   key.Binding
	Tab        key.Binding
	ToggleYolo key.Binding
	ShiftTab   key.Binding
	ModeMenu   key.Binding
}

func DefaultKeyMap() KeyMap {
	km := KeyMap{
		Quit: key.NewBinding(
			key.WithKeys("ctrl+x ctrl+c"),
			key.WithHelp("ctrl+x ctrl+c", "quit"),
		),
		Help: key.NewBinding(
			key.WithKeys("ctrl+h m"),
			key.WithHelp("ctrl+h m", "more"),
		),
		Commands: key.NewBinding(
			key.WithKeys("alt+x"),
			key.WithHelp("alt+x", "commands"),
		),
		Models: key.NewBinding(
			key.WithKeys("ctrl+c m"),
			key.WithHelp("ctrl+c m", "models"),
		),
		Suspend: key.NewBinding(
			key.WithKeys("ctrl+z"),
			key.WithHelp("ctrl+z", "suspend"),
		),
		Sessions: key.NewBinding(
			key.WithKeys("ctrl+c s"),
			key.WithHelp("ctrl+c s", "sessions"),
		),
		Tab: key.NewBinding(
			key.WithKeys("ctrl+x o"),
			key.WithHelp("ctrl+x o", "other window"),
		),
		ToggleYolo: key.NewBinding(
			key.WithKeys("ctrl+c y"),
			key.WithHelp("ctrl+c y", "toggle yolo"),
		),
		ShiftTab: key.NewBinding(
			key.WithKeys("ctrl+c tab"),
			key.WithHelp("ctrl+c tab", "cycle mode"),
		),
		ModeMenu: key.NewBinding(
			key.WithKeys("ctrl+c p"),
			key.WithHelp("ctrl+c p", "modes"),
		),
	}

	km.Editor.SendMessage = key.NewBinding(
		key.WithKeys("enter", "ctrl+c ctrl+c"),
		key.WithHelp("enter", "send"),
	)
	km.Editor.OpenEditor = key.NewBinding(
		key.WithKeys("ctrl+c e"),
		key.WithHelp("ctrl+c e", "open editor"),
	)
	km.Editor.Newline = key.NewBinding(
		key.WithKeys("shift+enter", "alt+enter", "ctrl+j"),
		key.WithHelp("ctrl+j", "newline"),
	)
	km.Editor.AddImage = key.NewBinding(
		key.WithKeys("ctrl+c a"),
		key.WithHelp("ctrl+c a", "add attachment"),
	)
	km.Editor.PasteImage = key.NewBinding(
		key.WithKeys("ctrl+c v"),
		key.WithHelp("ctrl+c v", "paste image from clipboard"),
	)
	km.Editor.PasteText = key.NewBinding(
		key.WithKeys("ctrl+y"),
		key.WithHelp("ctrl+y", "yank text"),
	)
	km.Editor.MentionFile = key.NewBinding(
		key.WithKeys("@"),
		key.WithHelp("@", "mention file"),
	)
	km.Editor.Commands = key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "commands"),
	)
	km.Editor.AttachmentDeleteMode = key.NewBinding(
		key.WithKeys("ctrl+c r"),
		key.WithHelp("ctrl+c r {i}", "delete attachment at index i"),
	)
	km.Editor.Escape = key.NewBinding(
		key.WithKeys("ctrl+g", "esc", "alt+esc"),
		key.WithHelp("ctrl+g", "cancel delete mode"),
	)
	km.Editor.DeleteAllAttachments = key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("ctrl+c r r", "delete all attachments"),
	)
	km.Editor.HistoryPrev = key.NewBinding(
		key.WithKeys("up", "alt+p"),
		key.WithHelp("alt+p", "previous history"),
	)
	km.Editor.HistoryNext = key.NewBinding(
		key.WithKeys("down", "alt+n"),
		key.WithHelp("alt+n", "next history"),
	)
	km.Editor.CopySelection = key.NewBinding(
		key.WithKeys("alt+w"),
		key.WithHelp("alt+w", "copy selection"),
	)
	km.Editor.CutSelection = key.NewBinding(
		key.WithKeys("ctrl+w"),
		key.WithHelp("ctrl+w", "kill selection"),
	)
	km.Editor.SelectAll = key.NewBinding(
		key.WithKeys("ctrl+x h"),
		key.WithHelp("ctrl+x h", "select all"),
	)

	km.Chat.NewSession = key.NewBinding(
		key.WithKeys("ctrl+c n"),
		key.WithHelp("ctrl+c n", "new session"),
	)
	km.Chat.AddAttachment = key.NewBinding(
		key.WithKeys("ctrl+c a"),
		key.WithHelp("ctrl+c a", "add attachment"),
	)
	km.Chat.Cancel = key.NewBinding(
		key.WithKeys("ctrl+g", "esc", "alt+esc"),
		key.WithHelp("ctrl+g", "cancel"),
	)
	km.Chat.Tab = key.NewBinding(
		key.WithKeys("ctrl+x o"),
		key.WithHelp("ctrl+x o", "other window"),
	)
	km.Chat.Details = key.NewBinding(
		key.WithKeys(detailsKey),
		key.WithHelp(detailsKey, "toggle details"),
	)
	km.Chat.TogglePills = key.NewBinding(
		key.WithKeys("ctrl+c t"),
		key.WithHelp("ctrl+c t", "toggle tasks"),
	)
	km.Chat.ToggleSidebar = key.NewBinding(
		key.WithKeys("ctrl+c b"),
		key.WithHelp("ctrl+c b", "toggle sidebar"),
	)
	km.Chat.CycleConversationDetails = key.NewBinding(
		key.WithKeys("ctrl+c d"),
		key.WithHelp("ctrl+c d", "cycle chat details"),
	)
	km.Chat.PillLeft = key.NewBinding(
		key.WithKeys("left"),
		key.WithHelp("←/→", "switch section"),
	)
	km.Chat.PillRight = key.NewBinding(
		key.WithKeys("right"),
		key.WithHelp("←/→", "switch section"),
	)

	km.Chat.Down = key.NewBinding(
		key.WithKeys("down", "ctrl+n"),
		key.WithHelp("↓/ctrl+n", "down"),
	)
	km.Chat.Up = key.NewBinding(
		key.WithKeys("up", "ctrl+p"),
		key.WithHelp("↑/ctrl+p", "up"),
	)
	km.Chat.UpDown = key.NewBinding(
		key.WithKeys("up", "down", "ctrl+p", "ctrl+n"),
		key.WithHelp("↑↓/ctrl+p/ctrl+n", "scroll"),
	)
	km.Chat.UpOneItem = key.NewBinding(
		key.WithKeys("shift+up", "alt+p"),
		key.WithHelp("alt+p", "previous item"),
	)
	km.Chat.DownOneItem = key.NewBinding(
		key.WithKeys("shift+down", "alt+n"),
		key.WithHelp("alt+n", "next item"),
	)
	km.Chat.UpDownOneItem = key.NewBinding(
		key.WithKeys("shift+up", "shift+down", "alt+p", "alt+n"),
		key.WithHelp("alt+p/alt+n", "select item"),
	)
	km.Chat.HalfPageDown = key.NewBinding(
		key.WithKeys("ctrl+c down"),
		key.WithHelp("ctrl+c down", "half page down"),
	)
	km.Chat.PageDown = key.NewBinding(
		key.WithKeys("pgdown", "ctrl+v", "space"),
		key.WithHelp("ctrl+v/space", "page down"),
	)
	km.Chat.PageUp = key.NewBinding(
		key.WithKeys("pgup", "alt+v"),
		key.WithHelp("alt+v", "page up"),
	)
	km.Chat.HalfPageUp = key.NewBinding(
		key.WithKeys("ctrl+c up"),
		key.WithHelp("ctrl+c up", "half page up"),
	)
	km.Chat.Home = key.NewBinding(
		key.WithKeys("home", "alt+<"),
		key.WithHelp("alt+<", "beginning"),
	)
	km.Chat.End = key.NewBinding(
		key.WithKeys("end", "alt+>"),
		key.WithHelp("alt+>", "end"),
	)
	km.Chat.EndFollow = key.NewBinding(
		key.WithKeys("ctrl+end"),
		key.WithHelp("ctrl+end", "end and follow"),
	)
	km.Chat.Copy = key.NewBinding(
		key.WithKeys("alt+w"),
		key.WithHelp("alt+w", "copy"),
	)
	km.Chat.ClearHighlight = key.NewBinding(
		key.WithKeys("ctrl+g", "esc", "alt+esc"),
		key.WithHelp("ctrl+g", "clear selection"),
	)
	km.Chat.Expand = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "expand/collapse"),
	)
	km.Chat.ScrollLeft = key.NewBinding(
		key.WithKeys("shift+left", "ctrl+x <"),
		key.WithHelp("ctrl+x <", "scroll left"),
	)
	km.Chat.ScrollRight = key.NewBinding(
		key.WithKeys("shift+right", "ctrl+x >"),
		key.WithHelp("ctrl+x >", "scroll right"),
	)
	km.Chat.FocusSidebar = key.NewBinding(
		key.WithKeys("right"),
		key.WithHelp("→", "focus sidebar"),
	)
	km.Chat.FocusChat = key.NewBinding(
		key.WithKeys("left"),
		key.WithHelp("←", "focus chat"),
	)
	km.Initialize.Yes = key.NewBinding(
		key.WithKeys("y", "Y"),
		key.WithHelp("y", "yes"),
	)
	km.Initialize.No = key.NewBinding(
		key.WithKeys("n", "N", "ctrl+g", "esc", "alt+esc"),
		key.WithHelp("n", "no"),
	)
	km.Initialize.Switch = key.NewBinding(
		key.WithKeys("left", "right", "tab"),
		key.WithHelp("tab", "switch"),
	)
	km.Initialize.Enter = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	)

	return km
}
