# Folio 1.1.1 verification

Verified locally on Windows with Microsoft Edge. Test documents and settings use separate QA directories; personal Markdown files are not edited.

## Automated checks

- Seven Go tests: version comparison, explicit saving and conflicts, file creation, request-origin protection, reserved Windows names, rename references, and library boundaries.
- `go vet ./...` and JavaScript syntax checks for both application scripts.
- Seventeen browser checks: reading, outline, relative document links, navigation history, source view, find, Unicode search, new documents, live preview, explicit save, cancelling discard, external-save conflicts, reload, Windows drive-root paths, Markdown sanitization, three viewport widths, and runtime errors.
- Layout sizes: 1440×900, 1024×768 and 800×600.

The deliberate save-conflict test receives HTTP 400. This is the expected refusal to overwrite a file changed by another editor.

## Windows desktop checks

- File and folder dialogs are owned by the Folio Edge window instead of an unowned PowerShell process.
- Folder selection uses the Windows Common Item Dialog with Explorer navigation and search.
- Cancelling returns to Folio and restores the open controls.
- Opening a Markdown document through the native dialog renders its content and outline.
- Portable and setup builds use the Windows GUI subsystem, without a console window.
- The graphical setup wizard completed an update of the existing per-user installation. The installed Folio.exe SHA-256 matches the packaged executable. Final-build folder selection returned successfully to the library.

## Repeating the browser checks

1. Copy `packaging/Sample` into a disposable test directory and add a UTF-8 file named `日本語 catatan.md` containing `# Catatan Unicode`.
2. Set `APPDATA` to a separate QA profile directory before starting `go run . --dev <test-directory>`.
3. Open the printed loopback URL with Playwright CLI and take a snapshot.
4. Run `playwright-cli run-code --filename=qa/browser-smoke.js`. It creates new QA notes in that test directory.
5. Read `window.__folioQA` with the CLI's `eval` command. Every check must report `pass: true`.

Screenshots are written to `output/playwright/`. They are local QA artifacts and are excluded from Git.

## Release limits

- Hosted GitHub Actions is blocked by an account billing lock, before build steps start. The release is built locally using `build-release.ps1` and uploaded manually.
- The application and setup are not Authenticode-signed. SHA256.txt verifies download integrity, not publisher identity.
- A Go race-detector run was unavailable because the local environment has no configured C compiler. Ordinary Windows tests and vet passed.
- Tests cover the listed scenarios, not every Windows configuration or device.
