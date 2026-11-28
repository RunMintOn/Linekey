## Inserting a snippet

Press **⌘ .** from any app. Type to search, then press **Enter** to paste into the field you were in. **⌥ Enter** copies instead, and **⌘ Enter** opens the chosen snippet in the quick panel for editing.

## Placeholders

Placeholders fill in when you insert. `{{date}}`, `{{time}}`, `{{clipboard}}` and `{{phrase:id}}` are filled automatically. `{{input:Name}}` and `{{select:Size=S,*M,L}}` ask you for a value first.

## Chinese translations

Use **Add Chinese** in the editor to save a translation alongside the original. Use **Parallel** to read both. If you edit the original later, the editor marks the translation as potentially out of date.

## Shortcuts

- Type to search. **Tab**, **Shift+Tab** or the arrow keys select a result without leaving the search field.
- **Escape** hides the quick panel.
- **⌘ ,** opens Manage from the quick panel, or Settings when Manage is already open.
- In Manage, **⌘ N** creates a phrase. Outside text fields, **⌘ F** focuses the phrase search, **⌘ D** duplicates the selected phrase, and **⌘ ⌫** opens the deletion confirmation.
- **⌘ S** saves the current phrase. Changes also save automatically.
- In the source editor, **⌘ F** searches, **⌘ ⌥ F** replaces, and **⌘ Z** undoes.

## Data

Linekey starts with its own configuration and database in
`~/Library/Application Support/caret/`. It does not import another application's
configuration or data automatically. The Data section of Settings can create or open a database.

External Skills are enabled by selecting a directory in Manage.

## Insertion permission

To paste snippets into other apps, enable **Linekey** in System Settings →
Privacy & Security → Accessibility. If the permission is missing at launch, select
**Open System Settings**. Turn on the switch for the app. If the app is missing from
the list, drag it in from the guide next to System Settings, then turn on its switch.

Choose **Not Now** to keep searching and copying snippets. You can reopen the guide
from **Open Settings** in the quick panel after a failed insertion.
