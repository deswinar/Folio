# Folio

A reader-first Markdown desktop app for Windows 11 (x64). Browse folders, read documents, and edit Markdown with a live side-by-side preview. Local files stay on your computer.

## Getting started

Use `Folio-Setup-1.1.1-x64.exe` for a graphical, per-user installation with Start menu access and a Windows uninstaller. Alternatively, extract `Folio-Windows-x64.zip` and run `Folio.exe` for portable use. Release downloads are available from [GitHub Releases](https://github.com/deswinar/Folio/releases) when published. Microsoft Edge is required. Close Folio before installing an update. Your library and settings are kept separately in `%APPDATA%\Folio Markdown`.

## Editor

Click **Edit** or press `Ctrl+E`. Format with the toolbar or shortcuts. Save explicitly with `Ctrl+S`. Folio checks the original file's content hash before saving, and refuses to overwrite changes from other applications. To create a file, use **New** or right-click a library folder. Read remains the default when opening documents.

| Shortcut | Action |
|---|---|
| Ctrl+E | Read / Edit |
| Ctrl+S | Save |
| Ctrl+N | New Markdown file |
| Ctrl+B / Ctrl+I | Bold / italic (in editor) |
| Ctrl+K | Insert link (in editor), search library otherwise |
| Ctrl+Alt+1 | Heading |
| Tab / Shift+Tab | Indent / outdent |
| Enter | Continue a non-empty list item |
| Ctrl+O / Ctrl+Shift+O | Open file / folder |
| Ctrl+F | Find in reading view |

## Versioning and releases

`VERSION` is the canonical app version (SemVer 2.0.0, stable `MAJOR.MINOR.PATCH`). Patch = fixes; minor = backward-compatible features; major = breaking changes. Tag releases `vX.Y.Z`; the CI workflow validates that the tag matches `VERSION`, runs tests, builds the Windows executable, generates the ZIP and SHA-256 checksum, and publishes a GitHub Release. Update checks are opt-in via Settings > About / updates. The checker queries public GitHub Releases, ignores prereleases and drafts, compares numeric versions, and only links to the matching release. It does not download or execute updates silently. For now, updates are manual to preserve user control until Authenticode signing and an independently verified updater are available.

See [RELEASING.md](RELEASING.md) and [CHANGELOG.md](CHANGELOG.md).

## Build and test

Requires Go 1.23+ and Node.js for JS syntax checks. Dependencies for rendering are vendored with license notices. On Windows run `build-windows.cmd` or `go build -trimpath -ldflags="-H=windowsgui -s -w" -o Folio.exe .`. On Linux `go run . --dev` starts a development session on loopback. `go test ./...` runs backend unit tests.

Run `./build-release.ps1` with Go, Node.js and Inno Setup 6/7 installed to build the GUI installer, portable ZIP and checksums. Supply `-Compiler <ISCC.exe path>` if needed.

Folio uses a local Go service with a random session URL and Microsoft Edge App Mode. It is not a native WinUI app. Raw HTML is discarded; remote images are not loaded. Markdown files are not transmitted to GitHub. The executable is currently unsigned. Windows SmartScreen may warn about unknown publisher; review the source and checksums before running. See QA.md for Windows testing and README.txt for operational notes.

Third-party notices: Marked and Prism (MIT). No license for Folio's own code has been selected by the owner yet.
