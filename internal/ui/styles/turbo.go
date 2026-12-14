package styles

import "charm.land/lipgloss/v2"

func turboBlueStyles() Styles {
	return turboBlueOverrides(quickStyle(turboBlueOpts()))
}

func turboBlueOpts() quickStyleOpts {
	cobalt := lipgloss.Color("#000080")
	ink := lipgloss.Color("#000040")
	white := lipgloss.Color("#ffffff")
	cyan := lipgloss.Color("#55ffff")
	amber := lipgloss.Color("#ffff55")
	green := lipgloss.Color("#80ff91")
	red := lipgloss.Color("#ff969e")
	lavender := lipgloss.Color("#d2afff")
	muted := lipgloss.Color("#b8c5ff")
	panel := lipgloss.Color("#17269a")

	return quickStyleOpts{
		primary: cyan, secondary: amber, accent: lavender, keyword: cyan,
		fgBase: white, fgSubtle: lipgloss.Color("#e0e7ff"),
		fgMoreSubtle: muted, fgMostSubtle: lipgloss.Color("#a5b5f8"),
		onPrimary: ink,
		bgBase:    cobalt, bgLeastVisible: lipgloss.Color("#101583"),
		bgLessVisible: panel, bgMostVisible: lipgloss.Color("#303eab"),
		separator: lipgloss.Color("#788fe9"),

		destructive: red, destructiveSubtle: lipgloss.Color("#702452"), error: red,
		warning: amber, warningSubtle: lipgloss.Color("#ffd780"), attention: amber, busy: amber,
		info: cyan, infoMoreSubtle: lipgloss.Color("#85dcff"), infoMostSubtle: lipgloss.Color("#a6daff"),
		success: green, successMoreSubtle: lipgloss.Color("#71e7ab"), successMostSubtle: lipgloss.Color("#6bcdc3"),
		yolo: amber, plan: cyan, planMoreSubtle: lipgloss.Color("#164a75"),

		diffInsertFg: green, diffInsertCodeBg: lipgloss.Color("#123962"), diffInsertGutterBg: lipgloss.Color("#102e57"),
		diffDeleteFg: red, diffDeleteCodeBg: lipgloss.Color("#502655"), diffDeleteGutterBg: lipgloss.Color("#40204d"),

		button: cyan, buttonSubtle: panel, buttonInactive: lipgloss.Color("#303eab"), buttonHovered: amber,

		ansiBlack: ink, ansiRed: lipgloss.Color("#ff7b89"), ansiGreen: lipgloss.Color("#66df91"), ansiYellow: lipgloss.Color("#ffd780"),
		ansiBlue: lipgloss.Color("#8fa8ff"), ansiMagenta: lipgloss.Color("#e395ff"), ansiCyan: lipgloss.Color("#60d7e8"), ansiWhite: muted,
		ansiBrightBlack: lipgloss.Color("#a5b5f8"), ansiBrightRed: red, ansiBrightGreen: green, ansiBrightYellow: amber,
		ansiBrightBlue: lipgloss.Color("#b4c6ff"), ansiBrightMagenta: lavender, ansiBrightCyan: cyan, ansiBrightWhite: white,
	}
}

func turboBlueOverrides(s Styles) Styles {
	opts := turboBlueOpts()
	s = legibleBadges(s, opts)
	double := lipgloss.DoubleBorder()
	square := lipgloss.NormalBorder()
	s.Dialog.View = s.Dialog.View.BorderStyle(double)
	s.Dialog.Quit.Frame = s.Dialog.Quit.Frame.BorderStyle(double)
	s.Dialog.AuthMethod.CardBlurred = s.Dialog.AuthMethod.CardBlurred.BorderStyle(square)
	s.Dialog.AuthMethod.CardFocused = s.Dialog.AuthMethod.CardFocused.BorderStyle(square)
	s.CompactDetails.View = s.CompactDetails.View.BorderStyle(double)
	s.Messages.PlanBox = s.Messages.PlanBox.BorderStyle(square)
	s.Pills.Focused = s.Pills.Focused.BorderStyle(square)
	s.Terminal.Border = s.Terminal.Border.BorderStyle(square)
	s.Terminal.BorderFocused = s.Terminal.BorderFocused.BorderStyle(double)

	s.Sidebar.Surface = lipgloss.NewStyle().Background(lipgloss.Color("#eeeae8")).Foreground(opts.onPrimary).Padding(1)
	s.Sidebar.SessionTitle = s.Sidebar.SessionTitle.Foreground(lipgloss.Color("#23368a")).Bold(true)
	s.Sidebar.SectionTitle = lipgloss.NewStyle().Foreground(lipgloss.Color("#6f2449")).Bold(true)
	s.Sidebar.SectionLine = lipgloss.NewStyle().Foreground(lipgloss.Color("#356b70"))
	s.Header.Wrapper = s.Header.Wrapper.Background(lipgloss.Color("#00505c"))
	s.Header.Diagonals = s.Header.Diagonals.Foreground(opts.secondary)
	s.Header.DiagonalsTrack = s.Header.DiagonalsTrack.Foreground(opts.primary)
	commandBlack := lipgloss.Color("#000000")
	s.Editor.Textarea.Focused.Base = s.Editor.Textarea.Focused.Base.Background(commandBlack)
	s.Editor.Textarea.Blurred.Base = s.Editor.Textarea.Blurred.Base.Background(commandBlack)
	s.Status.Help = s.Status.Help.PaddingLeft(0).Background(commandBlack)
	s.Status.ShortcutKey = lipgloss.NewStyle().Foreground(opts.secondary).Background(commandBlack).Bold(true)
	s.Status.ShortcutLabel = lipgloss.NewStyle().Foreground(opts.onPrimary).Background(lipgloss.Color("#70c7cb"))
	s.Help.ShortKey = s.Help.ShortKey.Foreground(opts.secondary)
	s.Help.FullKey = s.Help.FullKey.Foreground(opts.secondary)
	s.Dialog.Help.ShortKey = s.Dialog.Help.ShortKey.Foreground(opts.secondary)
	s.Dialog.Help.FullKey = s.Dialog.Help.FullKey.Foreground(opts.secondary)
	s.Pills.HelpKey = s.Pills.HelpKey.Foreground(opts.secondary)
	s.QuietMarkdown.Heading.BackgroundColor = hex(opts.secondary)
	s.QuietMarkdown.Heading.Color = hex(opts.onPrimary)
	s.QuietMarkdown.H1.BackgroundColor = hex(opts.secondary)
	s.QuietMarkdown.H1.Color = hex(opts.onPrimary)
	s.QuietMarkdown.Strong.BackgroundColor = hex(opts.secondary)
	s.QuietMarkdown.Strong.Color = hex(opts.onPrimary)
	s.Tool.JobToolName = s.Tool.JobToolName.Foreground(opts.secondary)
	s.Tool.JobAction = s.Tool.JobAction.Foreground(opts.secondary)
	s.Tool.JobDescription = s.Tool.JobDescription.Foreground(opts.secondary)
	s.Attachments.Normal = s.Attachments.Normal.Background(opts.bgLessVisible)
	s.Attachments.Deleting = s.Attachments.Deleting.Foreground(opts.onPrimary)
	s.Markdown.Code.Color = hex(opts.secondary)
	s.PlanMarkdown.Code.Color = hex(opts.secondary)
	codeSurface := lipgloss.Color("#000024")
	s.Tool.ContentLine = s.Tool.ContentLine.Background(codeSurface)
	s.Tool.ContentTruncation = s.Tool.ContentTruncation.Background(codeSurface)
	s.Tool.ContentCodeBg = codeSurface
	s.Tool.ContentCodeLine = s.Tool.ContentCodeLine.Background(codeSurface)
	s.Tool.ContentCodeTruncation = s.Tool.ContentCodeTruncation.Background(codeSurface)
	s.Tool.ContentLineNumber = s.Tool.ContentLineNumber.Background(codeSurface)
	codeBackground := hex(codeSurface)
	s.Markdown.CodeBlock.Color = hex(opts.fgSubtle)
	s.Markdown.CodeBlock.BackgroundColor = codeBackground
	s.PlanMarkdown.CodeBlock.BackgroundColor = codeBackground
	s.Markdown.CodeBlock.Chroma.Background.BackgroundColor = codeBackground
	s.Markdown.CodeBlock.Chroma.Punctuation.Color = hex(opts.fgMoreSubtle)
	return s
}
