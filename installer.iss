; ============================================================================
;  AINT Desktop Windows installer
;  ----------------------------------------------------------------------------
;  Requires Inno Setup 6+ (https://jrsoftware.org/isinfo.php)
;
;  Build the Windows binary FIRST (from PowerShell in the project root):
;      .\build.ps1
;  which produces bin\aint-desktop-windows-amd64.exe. Then compile this script
;  (ISCC.exe installer.iss) -> dist\aint-desktop-setup-<version>.exe.
;
;  Layout after install:
;      C:\Program Files\AINT Desktop\
;          aint-desktop.exe
;          assets\...                         (tray icon)
; ============================================================================

#define MyAppName "AINT Desktop"
#define MyAppPublisher "AINT"
#define MyAppExeName "aint-desktop.exe"

; App version lives in version.iss (single source of truth for all targets).
#include "version.iss"

[Setup]
; Unique, stable identifier for this application. Keep it the same across
; releases so upgrades are detected correctly.
AppId={{8D3B2C41-7A5E-4F06-9C1D-2E6A4B8F0D73}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={autopf}\AINT Desktop
DefaultGroupName=AINT Desktop
DisableProgramGroupPage=yes
UninstallDisplayName={#MyAppName}
UninstallDisplayIcon={app}\assets\trayicon.ico

; Installer icon (relative to this .iss file).
SetupIconFile=assets\trayicon.ico

; Install to the 64-bit Program Files folder (the binary is windows/amd64).
PrivilegesRequired=admin
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64

OutputDir=dist
OutputBaseFilename=aint-desktop-setup-{#MyAppVersion}

Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Tasks]
; Optional desktop shortcut in addition to the Start Menu entry.
Name: "desktopicon"; Description: "Create a &desktop shortcut"; GroupDescription: "Additional shortcuts:"; Flags: unchecked

[Files]
; ---------------------------------------------------------------------------
; The application binary (renamed to a friendly name).
; ---------------------------------------------------------------------------
Source: "bin\aint-desktop-windows-amd64.exe"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion

; ---------------------------------------------------------------------------
; Project assets (tray icon etc.), copied alongside the binary.
; ---------------------------------------------------------------------------
Source: "assets\*"; DestDir: "{app}\assets"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
; Start Menu entry.
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\assets\trayicon.ico"; Comment: "Launch {#MyAppName}"

; Optional desktop shortcut.
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\assets\trayicon.ico"; Comment: "Launch {#MyAppName}"; Tasks: desktopicon

[Run]
; Optionally launch AINT Desktop when the installer finishes.
; "nowait" is required: it is a system-tray app that keeps running until quit.
Filename: "{app}\{#MyAppExeName}"; Description: "Launch {#MyAppName} now"; Flags: nowait postinstall skipifsilent
