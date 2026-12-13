package keyseq

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"
)

func TestMatcherSequence(t *testing.T) {
	t.Parallel()
	var matcher Matcher
	binding := key.NewBinding(key.WithKeys("ctrl+c n"))

	require.True(t, matcher.Handle(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}))
	require.Equal(t, "ctrl+c", matcher.Pending())
	require.False(t, matcher.Handle(tea.KeyPressMsg{Code: 'n'}))
	require.Equal(t, "ctrl+c n", matcher.Sequence())
	require.Empty(t, matcher.Pending())
	require.True(t, matcher.Matches(tea.KeyPressMsg{Code: 'n'}, binding))
	require.False(t, matcher.Matches(tea.KeyPressMsg{Code: 'n'}, key.NewBinding(key.WithKeys("n"))))
}

func TestMatcherControlSequence(t *testing.T) {
	t.Parallel()
	var matcher Matcher
	binding := key.NewBinding(key.WithKeys("ctrl+x ctrl+c"))

	require.True(t, matcher.Handle(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl}))
	require.False(t, matcher.Handle(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}))
	require.True(t, matcher.Matches(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, binding))
}

func TestMatcherCancel(t *testing.T) {
	t.Parallel()
	var matcher Matcher

	require.True(t, matcher.Handle(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}))
	require.True(t, matcher.Handle(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl}))
	require.Empty(t, matcher.Pending())
	require.Empty(t, matcher.Sequence())
}

func TestMatcherOrdinaryKey(t *testing.T) {
	t.Parallel()
	var matcher Matcher
	msg := tea.KeyPressMsg{Code: 'p', Mod: tea.ModAlt}
	binding := key.NewBinding(key.WithKeys("alt+p"))

	require.False(t, matcher.Handle(msg))
	require.True(t, matcher.Matches(msg, binding))
}

func TestMatcherReset(t *testing.T) {
	t.Parallel()
	var matcher Matcher
	matcher.Handle(tea.KeyPressMsg{Code: 'h', Mod: tea.ModCtrl})
	matcher.Reset()
	require.Empty(t, matcher.Pending())
	require.False(t, matcher.Handle(tea.KeyPressMsg{Code: 'm'}))
	require.Empty(t, matcher.Sequence())
}

func TestMatcherConfiguredPrefixes(t *testing.T) {
	t.Parallel()
	matcher := NewMatcher("ctrl+c")

	require.False(t, matcher.Handle(tea.KeyPressMsg{Code: 'h', Mod: tea.ModCtrl}))
	require.Empty(t, matcher.Pending())
	require.True(t, matcher.Handle(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}))
	require.Equal(t, "ctrl+c", matcher.Pending())
}
