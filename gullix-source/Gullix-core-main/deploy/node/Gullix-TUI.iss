#ifndef AppVersion
  #define AppVersion "0.7.3"
#endif
#ifndef AppArchitecture
  #define AppArchitecture "amd64"
#endif
#ifndef ReleaseRoot
  #define ReleaseRoot "..\..\dist\node\Gullix-TUI-0.7.3-windows-amd64"
#endif
#ifndef OutputRoot
  #define OutputRoot "..\..\dist\node"
#endif

[Setup]
AppId={{89C70CD6-A52A-410D-B9A7-993A4874CD12}
AppName=Gullix TUI
AppVersion={#AppVersion}
AppPublisher=Gullix
DefaultDirName={localappdata}\Programs\Gullix TUI
DefaultGroupName=Gullix TUI
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
MinVersion=10.0
#if AppArchitecture == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#else
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
OutputDir={#OutputRoot}
OutputBaseFilename=Gullix-TUI-{#AppVersion}-windows-{#AppArchitecture}-Setup
LicenseFile={#ReleaseRoot}\LICENSE
UninstallDisplayIcon={app}\gullix-tui.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes
RestartApplications=no

[Files]
Source: "{#ReleaseRoot}\*"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Gullix TUI"; Filename: "{app}\gullix-tui.exe"; WorkingDir: "{app}"
Name: "{group}\Uninstall Gullix TUI"; Filename: "{uninstallexe}"

[Run]
Filename: "{app}\gullix-tui.exe"; WorkingDir: "{app}"; Description: "Launch Gullix TUI"; Flags: nowait postinstall skipifsilent
