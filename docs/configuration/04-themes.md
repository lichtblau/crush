---
title: Themes
summary: Preview, select, edit, and create the terminal palette that feels right.
description: Switch Crush themes from the command palette, edit colors live, save user themes globally, configure active_theme, use custom JSON palettes, and find all built-in theme identifiers.
tags: Themes, Switching Themes, Editing Themes, Built-In Themes
---

Crush ships with built-in color themes.

#### Switching Themes

Open the command palette with `M-x`, select **Themes**, and browse the list.
The UI previews each theme as you navigate. Press `RET` to confirm your
selection or `C-g` (or `ESC`) to cancel and revert the preview.

![The command palette](/img/crush/themes-modal.png)

#### Editing Themes

Open **Themes**, highlight the theme to customize, and press `C-c e`.
Changes preview live as you type. Press `RET` to save or `C-g` (or `ESC`) to
cancel and revert unsaved changes. User themes are stored globally in the
Crush config directory under `themes/`.

You can also select a theme directly in your config with `active_theme`:

```json
{
  "$schema": "https://charm.land/crush.json",
  "options": {
    "tui": {
      "active_theme": "gruvbox-dark"
    }
  }
}
```

Custom theme palettes are stored as JSON files in the global theme directory.
For example, `~/.config/crush/themes/my-theme.json`:

```json
{
  "base": "gruvbox-dark",
  "primary": "#ff6b6b",
  "bg_base": "#1a1a2e"
}
```

Select it by setting `active_theme` to `my-theme` or from the **Themes**
dialog.

And you can create a new theme directly from the **Themes** dialog too!

![New theme](/img/crush/custom-theme-ui.png)

#### Built-In Themes

| Theme             | Name                          |
| ----------------- | ----------------------------- |
| Charmtone Pantera | `charmtone-panther`           |
| Gruvbox Dark      | `gruvbox-dark`                |
| Keanu             | `keanu`                       |
| Rosé Pine         | `rose-pine`                   |
| Rosé Pine Moon    | `rose-pine-moon`              |
| Rosé Pine Dawn    | `rose-pine-dawn`              |
| KITT              | `kitt`                        |
| Turbo Blue        | `turbo-blue` (default)        |

Turbo Blue brings the DOS IDE look to Crush: white on cobalt, cyan
double-line dialog frames, and yellow keyboard hints. It keeps the animated
indicators and uses distinct colors for diffs, notices, and permission modes.
Set `options.tui.transparent` to `false` for the full cobalt background.

