package keyseq

import (
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type Matcher struct {
	pending  string
	current  string
	prefixes []string
}

func NewMatcher(prefixes ...string) Matcher {
	return Matcher{prefixes: prefixes}
}

func (m *Matcher) Handle(msg tea.KeyPressMsg) bool {
	m.current = ""
	if m.pending != "" {
		prefix := m.pending
		m.pending = ""
		if msg.String() == "ctrl+g" {
			return true
		}
		m.current = prefix + " " + msg.String()
		return false
	}
	keyName := msg.String()
	if m.prefixes == nil {
		switch keyName {
		case "ctrl+c", "ctrl+x", "ctrl+h":
			m.pending = keyName
			return true
		}
	} else if slices.Contains(m.prefixes, keyName) {
		m.pending = keyName
		return true
	}
	return false
}

func (m *Matcher) Matches(msg tea.KeyPressMsg, bindings ...key.Binding) bool {
	if m.current == "" {
		return key.Matches(msg, bindings...)
	}
	for _, binding := range bindings {
		if binding.Enabled() && slices.Contains(binding.Keys(), m.current) {
			return true
		}
	}
	return false
}

func (m *Matcher) Sequence() string {
	return m.current
}

func (m *Matcher) Pending() string {
	return m.pending
}

func (m *Matcher) Reset() {
	m.pending = ""
	m.current = ""
}
