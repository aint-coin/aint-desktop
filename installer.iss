; ============================================================================
;  Aint Desktop Windows installer
;  ----------------------------------------------------------------------------
;  Requires Inno Setup 6.3+ (https://jrsoftware.org/isinfo.php): the Java
;  runtime is downloaded during setup, which needs the download support added
;  in 6.3.
;
;  Build the Windows binary FIRST (from PowerShell in the project root):
;      .\build.ps1
;  which produces bin\aint-desktop-windows-amd64.exe. Then compile this script
;  (ISCC.exe installer.iss) -> dist\aint-desktop-setup-<version>.exe.
;
;  Aint Desktop needs a Java runtime (21 or newer) and the Aint node. Neither is
;  bundled: setup downloads the Eclipse Temurin JRE from Adoptium and installs
;  it before the wizard finishes (unless a Java runtime is already present), and
;  downloads the latest aint node jar and aint.conf from the aint-coin/aint
;  releases into the application folder.
;
;  Layout after install:
;      C:\Program Files\Aint Desktop\
;          aint-desktop.exe
;          assets\...                         (tray icon)
; ============================================================================

#define MyAppName "Aint Desktop"
#define MyAppPublisher "Aint"
#define MyAppExeName "aint-desktop.exe"

; Eclipse Temurin JRE (Adoptium) that setup downloads and installs. Bump the
; version, size and SHA-256 together when moving to a newer release.
#define JavaUrl "https://github.com/adoptium/temurin21-binaries/releases/download/jdk-21.0.13.1%2B2/OpenJDK21U-jre_x64_windows_hotspot_21.0.13.1_2.msi"
#define JavaSize "35_024_896"
#define JavaSHA256 "edd761b200d7896fc40382bc14c3e077c3d4d3011682157d4db6f487e2bce081"

; App version lives in version.iss (single source of truth for all targets).
#include "version.iss"

; The Java runtime is downloaded while setup runs, which Inno Setup only
; supports from 6.3 on.
#if VER < EncodeVer(6,3,0)
  #error Inno Setup 6.3 or newer is required to compile this installer
#endif

[Setup]
; Unique, stable identifier for this application. Keep it the same across
; releases so upgrades are detected correctly.
AppId={{8D3B2C41-7A5E-4F06-9C1D-2E6A4B8F0D73}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={autopf}\Aint Desktop
DefaultGroupName=Aint Desktop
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
; The Java runtime is required, so this task is always checked and is disabled
; in [Code] (see CurPageChanged): the user sees it but cannot turn it off.
Name: "javaruntime"; Description: "Download and install the Java runtime (required)"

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

; ---------------------------------------------------------------------------
; The Java runtime is not bundled: setup downloads it (in the "Preparing to
; install" step, before any file is installed) and installs it silently below,
; so it is in place before the wizard finishes. Skipped when a Java runtime is
; already installed. The hash protects the download against tampering.
; ---------------------------------------------------------------------------
Source: "{#JavaUrl}"; DestDir: "{tmp}"; DestName: "aint-java-runtime.msi"; \
    Hash: "{#JavaSHA256}"; ExternalSize: {#JavaSize}; \
    Flags: external download ignoreversion; \
    Tasks: javaruntime; Check: JavaNeeded

; ---------------------------------------------------------------------------
; Aint node files. The jar and aint.conf are downloaded by [Code] before the
; install step (the jar's asset name contains the version, so its URL is looked
; up in the latest aint release on GitHub); these entries move them from {tmp}
; into the application folder and register them for uninstall.
; ---------------------------------------------------------------------------
Source: "{tmp}\aint-all.jar"; DestDir: "{app}"; Flags: external ignoreversion
; The node's configuration is a user file: keep an existing one on upgrades.
Source: "{tmp}\aint.conf"; DestDir: "{app}"; Flags: external ignoreversion onlyifdoesntexist

[Icons]
; Start Menu entry.
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\assets\trayicon.ico"; Comment: "Launch {#MyAppName}"

; Optional desktop shortcut.
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\assets\trayicon.ico"; Comment: "Launch {#MyAppName}"; Tasks: desktopicon

[Run]
; Install the Java runtime that was downloaded above, silently and before the
; wizard finishes (this runs before the "launch" entry below, so the app always
; starts with a Java runtime available).
Filename: "{sys}\msiexec.exe"; \
    Parameters: "/i ""{tmp}\aint-java-runtime.msi"" /qn /norestart ADDLOCAL=FeatureMain,FeatureJavaHome,FeatureEnvironment"; \
    StatusMsg: "Installing the Java runtime..."; \
    Flags: waituntilterminated runhidden; \
    Tasks: javaruntime; Check: JavaNeeded

; Optionally launch Aint Desktop when the installer finishes.
; "nowait" is required: it is a system-tray app that keeps running until quit.
Filename: "{app}\{#MyAppExeName}"; Description: "Launch {#MyAppName} now"; Flags: nowait postinstall skipifsilent

[Code]
const
  { Latest aint release, as returned by the GitHub API. }
  AintReleasesApi = 'https://api.github.com/repos/aint-coin/aint/releases/latest';
  { The node jar is published as aint-all-<version>.jar, so its URL is looked up. }
  AintJarAssetKey = '"name":"aint-all-';
  AintDownloadUrlKey = '"browser_download_url":"';
  { aint.conf has the same name in every release. }
  AintConfUrl = 'https://github.com/aint-coin/aint/releases/latest/download/aint.conf';

var
  { Set at startup: True when no Java runtime was found and setup therefore has
    to download and install one. }
  JavaMissing: Boolean;
  { Downloads the Aint node files while showing the progress. }
  DownloadPage: TDownloadWizardPage;
  { URL of the node jar in the latest aint release. }
  AintJarUrl: String;
  { True once the node files are in the temp folder, so they are downloaded once. }
  DownloadsPrepared: Boolean;

{ True when setup still has to install the Java runtime. }
function JavaNeeded: Boolean;
begin
  Result := JavaMissing;
end;

{ Reports whether a Java runtime is registered. Temurin (Eclipse Adoptium),
  Oracle, Microsoft and other vendors register themselves under one of these
  keys, in either registry view. }
function IsJavaInstalled: Boolean;
begin
  Result :=
    RegKeyExists(HKLM64, 'SOFTWARE\Eclipse Adoptium\JRE') or
    RegKeyExists(HKLM64, 'SOFTWARE\Eclipse Adoptium\JDK') or
    RegKeyExists(HKLM64, 'SOFTWARE\JavaSoft\JRE') or
    RegKeyExists(HKLM64, 'SOFTWARE\JavaSoft\JDK') or
    RegKeyExists(HKLM64, 'SOFTWARE\Microsoft\JDK') or
    RegKeyExists(HKLM32, 'SOFTWARE\Eclipse Adoptium\JRE') or
    RegKeyExists(HKLM32, 'SOFTWARE\Eclipse Adoptium\JDK') or
    RegKeyExists(HKLM32, 'SOFTWARE\JavaSoft\JRE') or
    RegKeyExists(HKLM32, 'SOFTWARE\JavaSoft\JDK') or
    RegKeyExists(HKLM32, 'SOFTWARE\Microsoft\JDK');
end;

{ Returns the position of Sub in S at or after Start, or 0 when there is none. }
function PosFrom(const Sub, S: String; Start: Integer): Integer;
begin
  Result := Pos(Sub, Copy(S, Start, Length(S) - Start + 1));
  if Result > 0 then
    Result := Result + Start - 1;
end;

{ Asks GitHub for the latest aint release and remembers the URL of its node jar. }
function ResolveAintJar: Boolean;
var
  Lines: TStringList;
  Json: String;
  I, Start, Stop: Integer;
begin
  Result := False;
  AintJarUrl := '';
  Json := '';

  Lines := TStringList.Create;
  try
    try
      DownloadTemporaryFile(AintReleasesApi, 'aint-release.json', '', nil);
      Lines.LoadFromFile(ExpandConstant('{tmp}\aint-release.json'));
    except
      Log('Could not read the latest aint release: ' + GetExceptionMessage);
      Exit;
    end;

    { Join the lines, so the search does not depend on the JSON formatting. }
    for I := 0 to Lines.Count - 1 do
      Json := Json + Lines[I];
  finally
    Lines.Free;
  end;

  Start := Pos(AintJarAssetKey, Json);
  if Start = 0 then
  begin
    Log('The latest aint release has no aint-all-*.jar asset.');
    Exit;
  end;

  Start := PosFrom(AintDownloadUrlKey, Json, Start);
  if Start = 0 then
    Exit;
  Start := Start + Length(AintDownloadUrlKey);

  Stop := PosFrom('"', Json, Start);
  if Stop = 0 then
    Exit;

  AintJarUrl := Copy(Json, Start, Stop - Start);
  Result := AintJarUrl <> '';
  if Result then
    Log('Latest aint node jar: ' + AintJarUrl);
end;

// Downloads the node jar and aint.conf to the temp folder, where the [Files]
// entries pick them up, showing the download progress. Returns False when they
// could not be downloaded, so setup stops instead of installing without the node.
function PrepareDownloads: Boolean;
var
  Error: String;
begin
  Result := False;
  if DownloadsPrepared then
  begin
    Result := True;
    Exit;
  end;

  if not ResolveAintJar then
  begin
    if not WizardSilent then
      MsgBox('Could not find the latest Aint node download on GitHub.' + #13#10 +
        'Please check the internet connection and run the installer again.',
        mbCriticalError, MB_OK);
    Exit;
  end;

  if WizardSilent then
  begin
    { Nothing to show the progress on. }
    try
      DownloadTemporaryFile(AintJarUrl, 'aint-all.jar', '', nil);
      DownloadTemporaryFile(AintConfUrl, 'aint.conf', '', nil);
      DownloadsPrepared := True;
      Result := True;
    except
      Log('Downloading the Aint node files failed: ' + GetExceptionMessage);
    end;
    Exit;
  end;

  DownloadPage.Clear;
  DownloadPage.Add(AintJarUrl, 'aint-all.jar', '');
  DownloadPage.Add(AintConfUrl, 'aint.conf', '');
  DownloadPage.Show;
  try
    try
      DownloadPage.Download;
      DownloadsPrepared := True;
      Result := True;
    except
      if DownloadPage.AbortedByUser then
        Log('The Aint node download was aborted by the user.')
      else
      begin
        Error := Format('%s: %s', [DownloadPage.LastBaseNameOrUrl,
          GetExceptionMessage]);
        SuppressibleMsgBox(AddPeriod(Error), mbCriticalError, MB_OK, IDOK);
      end;
    end;
  finally
    DownloadPage.Hide;
  end;
end;

function InitializeSetup: Boolean;
begin
  JavaMissing := not IsJavaInstalled;
  Result := True;
end;

procedure InitializeWizard;
begin
  DownloadPage := CreateDownloadPage(SetupMessage(msgWizardPreparing),
    SetupMessage(msgPreparingDesc), nil);
  DownloadPage.ShowBaseNameInsteadOfUrl := True;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
begin
  Result := True;
  { Download the node files while leaving the "Ready to install" page, so the
    user sees the progress before anything is installed. }
  if CurPageID = wpReady then
    Result := PrepareDownloads;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Result := '';
  { Silent setups never visit the Ready page, so download here instead. }
  if (not DownloadsPrepared) and (not PrepareDownloads) then
    Result := 'The Aint node files could not be downloaded. Check the internet ' +
      'connection and run the installer again.';
end;

procedure CurPageChanged(CurPageID: Integer);
var
  Index: Integer;
begin
  if CurPageID = wpSelectTasks then
  begin
    { The task list is only populated once its page is shown. The Java runtime is
      required, so show its option checked and stop the user from clearing it.
      The item is found by caption because Inno Setup inserts group headers for
      the grouped tasks into the same list. }
    for Index := 0 to WizardForm.TasksList.Items.Count - 1 do
      if Pos('Java runtime', WizardForm.TasksList.ItemCaption[Index]) > 0 then
      begin
        WizardForm.TasksList.Checked[Index] := True;
        WizardForm.TasksList.ItemEnabled[Index] := False;
        if not JavaNeeded then
          WizardForm.TasksList.ItemCaption[Index] := 'Java runtime (already installed)';
      end;
  end
  else if (CurPageID = wpFinished) and JavaNeeded and not IsJavaInstalled then
    MsgBox('The Java runtime could not be installed automatically.' + #13#10 +
           'Aint Desktop needs Java 21 or newer to run: please install it from ' +
           'https://adoptium.net/ and then start Aint Desktop again.',
           mbInformation, MB_OK);
end;
