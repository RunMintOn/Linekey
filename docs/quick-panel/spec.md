# Quick panel specification

Scope: the quick panel that `⌘.` opens, including its in-panel snippet editor. In the manager window, retain the existing sidebar when showing Settings and update the quick panel preference.

The prototypes are visual references. The final shortcut, footer settings and snippet editor are specified below.

- [panel-interactions.html](panel-interactions.html) covers layout, rows, delete confirmation and footer previews. Open it and pick `B 画布`, `底部 文字`, `English`. It also shows the original hover actions.
- [panel-states.html](panel-states.html) covers the dynamic field form and the empty, paste-failure, and inserting states.
- [footer-reveal-prototype.html](footer-reveal-prototype.html) shows the footer reveal and compares Tab selection motion.

The prototypes use demo snippets.

## Before the redesign

The original offscreen render exposed three problems.

1. Two selection languages in one window. The sidebar fills with warm sand, list rows fill with the system accent `#2563eb`, because `snippetTheme` never sets `Accent`.
2. Four regions separated only by 1px rules, with the surface step between `#f4f3f0` and `#faf9f7` at 1.5 percent. Hierarchy comes from lines, not from surfaces.
3. The footer mixes three kinds of thing in one row: a count, key hints, and three buttons of equal weight, so the primary action has no visual primacy.

## Locked design

Layout `B`, canvas style: one continuous surface, no dividing rules, list rows at a fixed height, footer carrying keyboard hints. The quick panel uses English UI copy in both appearances.

### Window

760×520, frameless panel, corner radius 12 (unchanged from the current build). No title bar, no window chrome.

The panel hides when it loses keyboard focus. Reopening with `⌘.` resumes the current editor or dynamic field form with its unsaved values and focused field. If the search list was open, reopening follows the Search behavior below.

### Surface and color

Both appearances use the `B` palette, with adjusted muted and accent colors for contrast.

| Token | Dark | Light |
|---|---|---|
| Canvas | `#15141a` | `#f6f3ea` |
| Raised surface (fields) | `#1c1a21` | `#fdfbf6` |
| Lift (field focus) | `#26232b` | `#ffffff` |
| Text | `#efece6` | `#23222a` |
| Muted | `#9b958a` | `#68645c` |
| Accent | `#e77760` | `#a93c28` |
| Hairline | `rgba(255,255,255,.07)` | `rgba(35,30,20,.09)` |

Selected row: 7 percent text-color overlay on the canvas and a short leading marker. A separate 4 percent fill glides between hovered rows over 80 ms. Clicking replaces the hover with selection in the same frame. Scrolling clears the hover, and Reduce Motion skips its travel.

### Typography and rhythm

- Search input 19px, medium weight, tracking -0.008em, padding 21px 26px. The caret defaults to 1px wide. Settings → Quick panel → Search caret width accepts 1–4px in 0.5px steps and persists the choice.
- Row height 40px, padding 0 12px inside a list padded 0 14px.
- Title and preview share one baseline with a 10px gap.
- Row title 13.5px, semibold, at 84 percent text color, full text when selected.
- Row preview 11.5px, muted, single line, ellipsised.
- Footer 11px, padding 10px 18px 12px.

### Footer

The action footer is visible while Search contains a query or after the mouse moves at least 8 points within the panel. A stationary pointer at reopen leaves it collapsed when Search is empty. After a mouse reveal, it stays visible while the pointer is inside the window. Leaving returns it to the state dictated by Search.

The results viewport fits whole 40px rows. At 760×520, the list displays 11 rows when collapsed and 10 when expanded. A mouse reveal fades the action footer in over 125 ms, moving it up 4px. On pointer exit it fades out over 80 ms, then the extra row returns. Actions are disabled during the exit. Reduce Motion uses only the fade. Search changes show or hide the footer immediately.

Inserting and paste-permission guidance keep the footer visible. Copy and other feedback appear beside Search when the action footer is collapsed.

One structure for every item: a shortcut followed by a label.

`⌘N` New · `⌘,` Manage · `⌥↵` Copy · `⌘↵` Edit · `⌘⌫` Delete · `↵` Insert

New and Manage sit on the left, the four item actions on the right. Pressing a button deepens its fill immediately. The fill eases back over 80 ms on release while the label and click area stay in place. By default the shortcuts are plain text. Settings → Quick panel offers a persistent `Footer style` choice between `Text` and `Keycaps`. Keycap: 18px tall, min-width 20px, radius 4, 1px hairline, background 5 percent text color. In both styles, 11px shortcut glyphs share the action label's baseline.

### Keyboard

| Key | Action |
|---|---|
| `↑` `↓` | Move the selection |
| `↵` | Insert into the previous app |
| `⌥↵` | Copy to the clipboard |
| `⌘↵` | Edit the selected snippet in the quick panel |
| `⌘⌫` | Ask to delete the selected snippet |
| `⌘N` | Create a snippet in the quick panel |
| `⌘,` | Open the manager in its regular Manage view |
| `esc` | Cancel a delete, clear a nonempty search, or close the panel |

`Tab` and `⇧Tab` move the selection while keeping keyboard focus in Search. The leading marker and insertion target update with each key event. The selection fill glides between rows. At the viewport edge, the list scrolls smoothly to reveal the next row. Holding the key retargets both motions from their current positions. Wrapping and Reduce Motion switch immediately. If a paste fails for lack of permission, either key can move focus from Search to `Open Settings`.

### Row hover

The lighter hover fill follows the pointer without moving the insertion target. Use the footer or the keyboard to edit or copy the selected row.

### Delete

`⌘⌫` turns the row into a confirmation in place. An accent tint distinguishes the row. The snippet title stays fully legible, and the preview gives way to `↵ Delete snippet` and `esc Cancel`. Focus stays in Search. `↵` deletes, and `esc` or any arrow key cancels.

### Search

Placeholder `Search snippets`. The match count appears only while filtering, as `12 results`; an empty query shows no count.

Reopening the panel keeps the current query for the lifetime of the app, focuses and selects all the search text, and selects the first matching result.

### States

- Empty: `No snippets match “…”` plus `Try fewer characters, or clear the search`. Footer swaps to `esc Clear search` and `⌘N New`.
- Paste permission failure: the footer shows `Couldn’t paste.` and `Grant Accessibility in System Settings`, with a keyboard-accessible `Open Settings` button.
- Paste blocked before dispatch: the footer shows the error. Reopening keeps the selected snippet when it still matches the search. Variable forms keep their values and return to the last field for any pre-dispatch failure.
- Inserting: footer shows `Inserting…` and the Insert item is dimmed and inert, so a double press cannot insert twice.

On startup, the app checks its own Accessibility permission. If it is missing, the alert offers `Open System Settings` and `Not Now`. Opening settings goes directly to Accessibility and shows the current app bundle as a draggable item if the user needs to add it. The failed-paste footer opens the same guide. Search and copy remain available while permission is missing.

### Paste delivery

The panel remembers the app in front when it opens. Before sending `⌘V`, Linekey checks that this app is still in front. It sends the shortcut to that process. If the target has changed, the insertion stops and the panel keeps the error for the next time it opens.

Settings → Quick panel → Delay before paste sets an optional 0–100 ms wait after the panel closes. The default is 0 ms. Explicitly saved values carry over. Linekey publishes the snippet to the clipboard just before sending the shortcut. It restores the original clipboard only while it still owns the temporary contents. See the [reliability report](paste-reliability.md) for timing, stress tests and limits.

### New and Edit

New and Edit replace the search list inside the quick panel with the same form. The form has a Back control and four fields: title, content, format and status. New defaults to Plain text and Iterating. Edit preloads the selected snippet and keeps its other properties. The three visible formats are Plain text, Markdown and HTML. An existing snippet using the Markdown editor format retains its stored format when saved without changing the format.

`⌘↵` saves the form. Empty or duplicate titles get a message beside `Title`, and focus returns to that field. Saving or going back restores the search query and selection when that row still matches. Back or Escape asks before discarding changes and focuses `Keep editing`, with a visible outline. Continuing restores focus to the previous field. Settings is available from the manager sidebar, with the existing settings controls in the content area.

### Dynamic field form

Triggered by snippets containing `{{input:…}}` placeholders. The panel is replaced by a title, a sub-line, one field per placeholder, and the footer.

- Field label 10.5px, uppercase, tracked.
- Control: raised surface, radius 9, padding 9px 12px, 13.5px text. Focused control steps up to the lift color and gets a visible outline.
- Text, textarea (62px, line-height 1.6) and select are the supported kinds.
- `↵` moves to the next field, and the last field submits. `⇧↵` adds a newline in a textarea. `⌘↵` submits from anywhere. `esc` returns to the list.
- The footer shows `↵ Insert` when the last field has focus. A focused textarea shows `⇧↵ New line` beside its label.

## Deliberate removals

- The `···` menu. `Copy ID` and `Duplicate` are in the manager, and delete moves to `⌘⌫`.
- The Manage and Settings buttons in the panel header. Manage moves to the footer. Settings is a sidebar item in the manager. `Footer style` replaces `Show settings button`.
- Right-click. Trackpad two-finger click on a floating panel is undiscoverable, and it was a second path to the same actions.

## Implementation notes

See the [MyGo native UI notes](../mygo-native-ui.md) for the verified APIs. Two useful details:

- `ui.Theme` carries `Radius`, `Spacing`, `Font`, `FontSize`, and about twenty color slots, so the palette above maps onto a copied theme.
- `ui.TextInputBase` / `ui.TextAreaBase` draw no chrome. `ui.TextInput` and `ui.TextArea` are those bases plus `Padding`, `Radius`, `Surface` and a 1px `Border` (`ui/textinput.go:17`), so the field look is set on the base instead of overridden.

## Touch points

- `native_panel.go` and `native_panel_forms.go`: panel, footer, deletion, fields and editor.
- `native_permissions.go`: startup permission check and the Accessibility guide.
- `native_style.go`: quick panel theme and neutral list selection.
- `main.go`: window size and desktop routing for `⌘,`.
- `native_manager.go` and `native_settings.go`: Settings in the manager sidebar and the footer style preference.

## Rejected alternatives

Recorded so a later pass does not reopen them without new evidence.

- **Two-line rows** (title above preview): rejected. Layout `B` in the prototype is one line, title left, preview to its right on the same baseline. Shipping two lines matched neither the prototype nor the approved screenshots.
- **A second modal stacked on the panel** for New and Edit, as the web version did: rejected. The panel swaps its body for the form and returns with `‹ Back`, which keeps one window and one focus path.
- **`⌘⇧M` for Manage**: rejected. `⌘,` opens Manage, the same key that Settings already used. The keycaps footer and the shortcut table both say `⌘,`.
- **`⌘,` landing on the manager's Settings page, or opening a separate settings surface**: rejected. It opens Manage in its normal view; Settings is a sidebar item there, as in the web version.
- **A gear button in the panel header, with `Show settings button`**: removed. It was the only thing that preference controlled.
- **Keycap chips as the default footer**: rejected. Text is the default; keycaps stay as a preference.

## Verification

Run `CARET_TEST_SCREENSHOTS="$(mktemp -d)" go test -run TestNative -count=1 .` to render the panel and manager offscreen. The suite covers:

- the hover fill glides between results and gives way to selection on click
- holding Tab keeps the selection fill moving, scrolls smoothly past the viewport edge, and updates the insertion target immediately
- the footer fades before the list expands, and button fill eases back on release
- `⌘⌫` arming, confirming, cancelling
- `⌥↵`, `⌘↵`, `⌘N`, `⌘,` dispatch
- reopening preserves and selects the query, so `↵` can repeat an insertion and typing can replace the query
- empty, paste-failure and inserting footers
- the field form: `↵` walks the fields, the last one submits, `⌘↵` submits anywhere
- light and dark screenshots at 760×520 with long and short titles

The [hidden-window package test](../build.md) covers search, insertion with a clipboard substitute, and navigation to Manage and Settings. See the [verification record](verification.md) for desktop checks still pending.
