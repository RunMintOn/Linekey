<p align="right"><sub>English · <a href="README.zh-CN.md">简体中文</a></sub></p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/img/linekey-lockup-dark.png">
    <img src="assets/img/linekey-lockup-light.png" width="330" alt="Linekey">
  </picture>
</p>

<p align="center">
  Write it once, paste it anywhere.<br>
  A local text expander and snippet manager for macOS.
</p>

<p align="center">
  <sub>macOS 12+ · Apple Silicon · Local SQLite · No telemetry</sub>
</p>

---

Most sentences get written twice. Linekey keeps them as snippets. Press `⌘.`, type a few letters, hit Return, and the text lands at your cursor. Email templates, code blocks and AI prompts share one library, stored in a SQLite file on your Mac.

<p align="center">
  <img src="screenshots/quick-panel.png" width="740" alt="The Linekey quick panel">
</p>

## Contents

[Features](#features) · [Placeholders](#placeholders) · [Shortcuts](#shortcuts) · [Privacy](#privacy) · [Getting started](#getting-started) · [Usage](#usage) · [Troubleshooting](#troubleshooting) · [Build from source](#build-from-source) · [FAQ](#faq) · [Support](#support)

## Features

|  |  |
|:--|:--|
| **Open anywhere**<br>`⌘.` opens the panel over any app. Search, press Return, and the text goes into the field you were typing in. | **Relevance search**<br>Titles, bodies and multi-word queries rank together. Type `/` to search external Skills. |
| **Dynamic placeholders**<br>Dates, clipboard, dropdowns and one-off inputs resolve at insertion time, so the same snippet never goes stale. | **Keyboard only**<br>`Tab` and `↑ ↓` move the selection while the focus stays in the search field. |
| **Organize and archive**<br>Categories, status, notes and a usage ranking live in a separate manager window. | **External Skills**<br>Point Linekey at a folder, preview an entry, then copy or insert the whole file. |
| **Markdown and HTML**<br>Snippets keep bold, lists and links when they land in a rich text field. | **Chinese translations**<br>Keep a hand-written translation beside the original and get reminded when the source changes. |
| **Light and dark**<br>Follow the system or pick a side, across the panel, manager and settings. | **Localized starter snippets**<br>Sample snippets are available in English, German, Spanish, French, Italian and Portuguese. |

Works with Microsoft Office (Word, Excel, Outlook), Gmail, Chrome, Firefox, Edge, VS Code, Visual Studio, ChatGPT, MidJourney, and anything else that accepts a paste.

<p align="center">
  <img src="screenshots/manager.png" width="880" alt="The Linekey manager window">
</p>

## Placeholders

Write a placeholder in a snippet and it resolves when you insert it.

| Type | Syntax | Example |
|------|--------|---------|
| Date | `{{date}}` `{{date:long}}` `{{date:+7}}` | `2024-01-15`, `January 15, 2024` |
| Date + format | `{{date:-7\|long}}` `{{date:+30\|DD/MM/YYYY}}` | Offset with a custom format |
| Time | `{{time}}` `{{time:12h}}` | `14:30`, `2:30 PM` |
| Date and time | `{{datetime}}` `{{datetime:-1\|short}}` | `2024-01-15 14:30` |
| Clipboard | `{{clipboard}}` | Current clipboard contents |
| Input | `{{input:Name}}` `{{input:Email=default}}` | Ask for a value first |
| Select | `{{select:Size=S,*M,L}}` | Dropdown, `*` marks the default |
| Multiline | `{{textarea:Notes}}` | Ask for a paragraph first |
| Locale | `{{date@de}}` `{{date:long@en-US}}` | Localized formats |
| Cross-reference | `{{phrase:a1b2c3d}}` | Embed another snippet by short ID |

`\{{date}}` inserts a literal `{{date}}`. Copy a short ID from the three-dot menu to cross-reference it. Nested snippets resolve recursively, with loop protection.

## Shortcuts

| Action | Keys |
|:--|:--|
| Open the quick panel | `⌘.` |
| Move the selection | `Tab` / `⇧Tab`, or `↑` `↓` |
| Insert the selected snippet | `Enter` |
| Copy to the clipboard only | `⌥Enter` |
| Open the manager window | `⌘,` |
| Close the panel | `Esc` |

## Privacy

- **Your data stays here.** Snippets live in a local SQLite file you can move into iCloud Drive, Google Drive or Dropbox to sync yourself.
- **No accounts, no servers.** Nothing to sign up for, and no backend collecting text.
- **No telemetry.** No usage stats, no analytics.
- **Open source.** Linekey's own code is available under the [MIT License](LICENSE).

## Getting started

### Requirements

macOS 12 or later, Apple Silicon.

### Install

Download `linekey-<version>-arm64.dmg` from the [latest release](https://github.com/RunMintOn/Linekey/releases/latest), open it, and drag Linekey onto the Applications folder in the window.

The download carries an ad-hoc signature and no notarization, so macOS blocks the first launch. Approve it once:

1. Double-click Linekey. macOS reports that it cannot verify the app, and the app does not open. Dismiss the dialog.
2. Open System Settings → Privacy & Security, scroll to Security, and click **Open Anyway** next to Linekey.
3. Enter your password, then confirm **Open**.

Later launches need no approval. Each version has a new ad-hoc signature, so the first launch after an update asks again, and macOS treats the update as a new app. Repeat the Accessibility step below after updating, removing the old Linekey entry from the list first.

If macOS instead reports that the app is damaged, clear the download quarantine flag and open it again:

```bash
xattr -dr com.apple.quarantine /Applications/Linekey.app
```

Linekey needs Accessibility permission before it can paste into another app. Allow it in System Settings → Privacy & Security → Accessibility. It uses its own bundle identifier `local.caret.desktop`, so permission granted to other apps does not carry over.

### First minute

1. Press `⌘.` to open the panel.
2. Type a few letters to search.
3. Press `Enter`, and the text lands at the cursor.

## Usage

- **New snippet.** Click `+` in the panel, or press `⌘N` in the manager.
- **Edit a snippet.** Select it in the manager, or choose `Edit Phrase` from the panel's `More` menu.
- **Delete a snippet.** Choose `Delete phrase` in the manager's properties pane and confirm.
- **Copy only.** Click Copy, or press `⌥Enter` to leave the text on the clipboard.
- **Hide the panel.** Press `Esc`. It stays in the menu bar; click the page-cut icon to bring it back.
- **Theme.** Follow the system in Settings, or pin light or dark.
- **Database location.** Point Settings at a cloud folder to share one library across Macs.

## Troubleshooting

- **The shortcut does nothing.** Check that Linekey is still running in the background and restart it if needed. The menu bar icon always opens the panel.
- **The text does not land in the target app.** Re-check Accessibility permission. If an update changed the signing identity, remove the old entry from the list and add it again.

## Build from source

Needs Go 1.27.3 or later and Git.

```bash
# development
CARET_PROFILE=/tmp/caret-dev go tool mygo dev

# tests
go test ./...

# production build, .app only
go tool mygo build -skip-dmg

# .app and DMG
go tool mygo build
```

Local builds use an ad-hoc signature by default and require no Apple Developer certificate. If you are replacing an existing signed build, use its bundle identifier and signing identity to preserve Accessibility permission. Developer ID signing and notarization for downloadable releases are set up separately.

Upgrading from Caret or Text Snippets reuses the configuration and database in `~/Library/Application Support/caret/`, including a custom `dbPath` from the config.

A trial build runs `python3 scripts/build-native-preview.py` and produces `build/native-preview/darwin-arm64/Linekey Preview.app`. It uses its own bundle identifier and the `~/Library/Application Support/caret-native-preview/` data directory. Quit the running Linekey before testing `⌘.`.

Offscreen and packaging checks for the native windows are documented in [Building and testing Linekey](docs/build.md).

## FAQ

- **How do I sync across Macs?** Point the database location in Settings at a cloud folder.
- **Does anything leave my Mac?** No. Linekey only reads and writes local files.
- **Can I install it on more than one Mac?** Yes.
- **Can I build it myself?** Yes, see [Build from source](#build-from-source).

## Support

Help ships inside the app. Open it from Manage → Settings → About → Documentation. There is no online purchase, auto-update or remote support channel yet.

**Credits.** Linekey's early development took inspiration from PhraseVault. See the [in-app credits](templates/markdown/credits.md) and the [Marcellus font license](assets/licenses/font-marcellus.md).

**Icons.** The “page cut” app icon is generated by `swift scripts/generate-app-icon.swift` into `assets/img/caret.png`, a 1024×1024 PNG with transparent edges. The menu bar icon is generated by `swift scripts/generate-icon.swift` and switches with the menu bar as a template image. The README wordmark reuses the same plum and cream with Marcellus, rendered once for each appearance.

<p align="center">
  <sub>Made for macOS · Local first · No account</sub>
</p>
