# Saved Chinese reading

- Local phrases in Manage have an independent Chinese translation. External Skills are unchanged.
- Users paste and edit translations manually. No translation service or API settings.
- Reuse the existing autosave workflow and SQLite database. Keep the English body and quick copy/insert semantics unchanged.
- Switch the body area between original, side-by-side English/Chinese, and Chinese-only. Remember the last chosen mode.
- Without a translation, show the original and an Add Chinese action.
- Chinese opens as rendered Markdown; editing is an explicit inline action.
- Reading modes hide the properties panel to give long text enough room. Original mode retains the existing properties.
- Store the original text at the time the translation is edited. If the current original differs, retain the translation and show an update reminder. Editing the translation establishes a new source baseline.
- Schema V5 adds `translation` and `translation_source`. Quick-panel edits preserve both fields.
