FOLIO  |  Markdown reader and editor for Windows
Version 1.1.0  •  Windows 11 x64

GET STARTED
1. Extract the ZIP to a folder.
2. Open Folio.exe (portable). No admin rights or separate runtime install.
   Alternatively, run Install.cmd to install for your Windows account and
   add Start menu shortcuts. You can choose Folio in Windows Open with.
3. Select Open folder to add a Markdown library, or Open file.
   Try the included Sample folder if you want to explore the app.

READING
- Read is the default. Source is read-only; use Edit to make changes.
- Multiple folders, nested tree, recent files, tabs, navigation history.
- Right-click a folder to create a subfolder, rename, or reveal in Explorer.
  Removing a library root does not delete the files on disk.
- Search names or contents, find text, jump to headings, copy code.
- Light / dark / system, focus, zoom, comfortable or wide layout.
- Markdown tables, tasks, links, code, local images, auto-reload, print.

EDITING
- Edit or Ctrl+E opens Markdown with live preview; Ctrl+S saves.
- Use the toolbar for headings, bold, lists, links, tables and code.
- New creates a Markdown file in a library folder.
- Changes are saved explicitly; external conflicts are not overwritten.
- Settings > About / updates checks public GitHub Releases.
- To update, close Folio and install or replace the executable from the new ZIP.

SHORTCUTS
Ctrl+O        Open file
Ctrl+Shift+O  Open folder
Ctrl+K        Search library (insert link in editor)
Ctrl+F        Find in document
Ctrl+B        Toggle library (bold in editor)
Alt+Left/Right Navigate history
Ctrl+W        Close active tab (where not reserved by Edge)
F11           Focus (where not reserved by Edge)
Ctrl+Plus/Minus/0  Reading zoom

TECHNICAL NOTES
Folio is a local Windows executable that uses Microsoft Edge app mode
as its desktop rendering surface. Edge must be installed and enabled.
No internet is required to render local Markdown. The local service
binds to 127.0.0.1 on a random port with a random session URL. Raw HTML
is not rendered; remote images are intentionally not loaded. Only files
within the library or explicitly selected files are read. Local images
are constrained to permitted folders. Folder creation and rename are
explicit operations. No permanent deletion function is provided.
Settings/recent files are stored in %APPDATA%\Folio Markdown\settings.json.
Search: up to 12,000 Markdown files scanned, up to 200 results; content
search scans files <=1 MB. Document size limit: 16 MB. Mermaid and LaTeX
rendering are not implemented. .mdx is shown as Markdown without JSX.

The executable is not Authenticode-signed. Windows SmartScreen may show
an unknown publisher warning. Inspect the source and hash if desired;
respect any organizational security restrictions. The app was built on
Linux for Windows x64, and the UI/file API were tested on Linux using
Chromium with a local test bridge. Native Windows execution, file picker,
Edge window lifecycle, and installation were not tested on Windows.
The GitHub update checker does not install updates automatically.

UNINSTALL
For the installed version, close Folio and run Uninstall Folio from Start.
Settings and Markdown files are kept. Portable users can delete Folio.exe.

Third-party components: Marked and Prism (MIT). See license files.
