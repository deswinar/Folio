#define AppVersion Trim(FileRead(FileOpen(AddBackslash(SourcePath) + "..\VERSION")))
[Setup]
AppId={{375B6A41-E0D6-451E-A334-213483EC625A}
AppName=Folio
AppVersion={#AppVersion}
AppPublisher=deswinar
AppPublisherURL=https://github.com/deswinar/Folio
AppSupportURL=https://github.com/deswinar/Folio/issues
DefaultDirName={localappdata}\Programs\Folio Markdown
DefaultGroupName=Folio
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
WizardStyle=modern
WizardSizePercent=110
SetupIconFile=..\ui\icon.ico
UninstallDisplayIcon={app}\Folio.exe
OutputDir=..\dist
OutputBaseFilename=Folio-Setup-{#AppVersion}-x64
Compression=lzma2
SolidCompression=yes
CloseApplications=yes
RestartApplications=no
DisableProgramGroupPage=yes
ChangesAssociations=yes

[Tasks]
Name: desktopicon; Description: "Create a desktop shortcut"; Flags: unchecked

[Files]
Source: "..\staging\Folio.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\README.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\MARKED-LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\PRISM-LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\packaging\Sample\*"; DestDir: "{app}\Sample"; Flags: ignoreversion recursesubdirs

[Icons]
Name: "{autoprograms}\Folio"; Filename: "{app}\Folio.exe"
Name: "{autodesktop}\Folio"; Filename: "{app}\Folio.exe"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Classes\Applications\Folio.exe"; ValueType: string; ValueName: FriendlyAppName; ValueData: "Folio Markdown"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Classes\Applications\Folio.exe\shell\open\command"; ValueType: string; ValueData: """{app}\Folio.exe"" ""%1"""
Root: HKCU; Subkey: "Software\Classes\Applications\Folio.exe\SupportedTypes"; ValueType: string; ValueName: .md
Root: HKCU; Subkey: "Software\Classes\Applications\Folio.exe\SupportedTypes"; ValueType: string; ValueName: .markdown
Root: HKCU; Subkey: "Software\Classes\Applications\Folio.exe\SupportedTypes"; ValueType: string; ValueName: .mdown
Root: HKCU; Subkey: "Software\Classes\Applications\Folio.exe\SupportedTypes"; ValueType: string; ValueName: .mkd
Root: HKCU; Subkey: "Software\Classes\Applications\Folio.exe\SupportedTypes"; ValueType: string; ValueName: .mdx

[Run]
Filename: "{app}\Folio.exe"; Description: "Open Folio"; Flags: nowait postinstall skipifsilent
