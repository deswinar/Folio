# Changelog

## [1.1.1]

- Replace unowned PowerShell dialogs with Windows Common Item Dialogs owned by the Folio window.
- Prevent concurrent selection dialogs and restore open controls after cancellation or errors.
- Preserve Windows drive-root paths when creating files; validate reserved folder/file names consistently.
- Return JSON error headers correctly.
- Add a graphical per-user setup EXE and uninstaller, plus shared local/CI packaging.

## [1.1.0]

### Added
- Explicit Edit mode, split live preview, editor-only layout, formatting toolbar and Markdown shortcut help.
- Create Markdown files from the library, keyboard or top bar.
- Save with content-revision conflict detection; prompt before discarding unsaved edits.
- Version display, stable release check, SemVer comparison and tagged release automation with checksums.

### Changed
- Read stays the default mode for each newly opened document.
- Editor keyboard shortcuts take precedence over library shortcuts while typing.
- Automatic reload is paused during editing to protect drafts.

## [1.0.0]

- Reader-first Markdown viewer, library tree, tabs, search, outline, themes, focus mode, local images, and print.
