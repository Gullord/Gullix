#ifndef AppVersion
  #define AppVersion "0.5.0"
#endif
#ifndef AppArchitecture
  #define AppArchitecture "amd64"
#endif
#ifndef ReleaseRoot
  #define ReleaseRoot "..\build\windows\x64\runner\Release"
#endif
#ifndef OutputRoot
  #define OutputRoot "..\dist"
#endif
[Setup]
SetupArchitecture=x64
AppId={{B8C34FA9-4E29-4F68-A979-EE813B3A1977}
AppName=Gullix
AppVersion={#AppVersion}
AppPublisher=Gullix
AppPublisherURL=https://2t2t.top
DefaultDirName={localappdata}\Programs\Gullix
DefaultGroupName=Gullix
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
#if AppArchitecture == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#else
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
MinVersion=10.0
OutputDir={#OutputRoot}
OutputBaseFilename=Gullix-Windows-{#AppArchitecture}-Setup
SetupIconFile=..\assets\branding\gullix.ico
UninstallDisplayIcon={app}\gullix_desktop.exe
LicenseFile=..\LICENSE
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes
RestartApplications=no
[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Additional shortcuts:"; Flags: unchecked
[Files]
Source: "{#ReleaseRoot}\*"; DestDir: "{app}"; Excludes: "*.pdb,*.ilk,*.lib,*.exp"; Flags: ignoreversion recursesubdirs createallsubdirs
[Icons]
Name: "{group}\Gullix"; Filename: "{app}\gullix_desktop.exe"
Name: "{autodesktop}\Gullix"; Filename: "{app}\gullix_desktop.exe"; Tasks: desktopicon
[Run]
Filename: "{app}\gullix_desktop.exe"; Description: "Launch Gullix"; Flags: nowait postinstall skipifsilent
