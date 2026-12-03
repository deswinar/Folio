# Release process

1. Update `VERSION` and `CHANGELOG.md` in a reviewed commit; use SemVer stable versions.
2. Run `go test ./...`, `go vet ./...`, `node --check ui/app.js`, `node --check ui/editor.js` and verify Windows UI manually.
3. Merge the change to `main`; push a tag matching `VERSION` (e.g. `git tag -a v1.1.0 -m "Folio 1.1.0"` and `git push origin v1.1.0`). Never reuse a published tag. A published release should remain immutable.
4. GitHub Actions verifies the tag, tests the code, creates the Windows ZIP and SHA256.txt, then publishes release assets. Download and smoke test on Windows before recommending the release.
5. Users open Settings > About / updates; if a newer stable release is available they can review notes and download the ZIP. For an installed copy, close the old Folio and run the new Install.cmd; for portable, close Folio and replace Folio.exe. Settings and source Markdown files remain separate. Keep the prior ZIP for rollback.

## Security and reliability

- Build artifacts come from tagged commits; compare the downloaded ZIP against SHA256.txt (`Get-FileHash -Algorithm SHA256 .\Folio-Windows-x64.zip`). A checksum detects corruption; it does not replace Authenticode or a signed manifest.
- Use least-privilege GitHub Actions permissions; only the release job receives `contents: write`. Protect main and release tags in repository settings. Require reviews and CI for changes.
- Do not silently install unsigned executable files. Production automatic installation requires signed artifacts, pinned publisher trust, transactional replacement, recovery and a Windows test matrix. This implementation provides check-and-download, not an unattended updater.
