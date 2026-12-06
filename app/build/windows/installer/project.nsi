Unicode true

####
## The Windows installer, built by `wails build -nsis` (npm run release).
##
## Wails fills in the INFO_* values and its macros from wails.json, in
## "wails_tools.nsh" beside this file (generated, not in git). To work on
## the installer alone, build once with -nsis so that file exists, then:
## > makensis -DARG_WAILS_AMD64_BINARY=..\..\bin\bruv.exe project.nsi
##
## It carries two programs: bruv.exe, the desktop app (from Wails), and
## bruv-server.exe, BRUV Server without the desktop app, which
## scripts/release.mjs builds into build\server first. The service, its
## tray, its command lines and the updater's task all run bruv-server.exe,
## so it is installed whichever is chosen.
####

# BRUV 2.0 installs beside BRUV 1.0, not over it: its own folder, its own
# entry in Add/Remove Programs, its own shortcuts and its own service
# (internal/daemon). Both programs are called bruv.exe, so nothing here
# may act on "bruv.exe" by name alone. If 2.0 is one day to replace 1.0
# in place, these four names are what changes.
!define UNINST_KEY_NAME "BRUV-2"
!define BRUV_DISPLAY_NAME "BRUV 2"
!define BRUV_FOLDER_NAME "BRUV 2"
!define BRUV_SERVICE "BRUV-Server-2"
# Where the service keeps its data, under %PROGRAMDATA% (internal/daemon).
!define BRUV_MACHINE_FOLDER "bruv-2"
!define BRUV_PORT "9870"
# The Start menu's entry for BRUV Server's icon in the tray, where the
# server is installed without the desktop app (internal/servertray).
!define BRUV_TRAY_NAME "BRUV Server 2"
# Left beside the program when the desktop app and the server are
# installed together: each user's app uses that server from its first
# start (internal/locallink).
!define BRUV_LINK_MARKER "use-local-server"
# BRUV Server's program, and where the release build leaves it.
!define BRUV_SERVER_PROGRAM "bruv-server.exe"
!define BRUV_SERVER_BUILT "..\..\server\bruv-server.exe"

!include "wails_tools.nsh"

# The version information for this two must consist of 4 parts
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "${INFO_PRODUCTNAME} Installer"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

# Enable HiDPI support. https://nsis.sourceforge.io/Reference/ManifestDPIAware
ManifestDPIAware true

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "nsDialogs.nsh"
!include "Sections.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_FINISHPAGE_NOAUTOCLOSE
!define MUI_ABORTWARNING

# --- Pages ---
#
# The components page chooses the desktop app, the server, or both. The
# desktop app is ticked; the server is not: most people don't want a
# service running on their computer.

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
# Asks for the server's first vault, only when the server is being
# installed for the first time (VaultPageShow).
Page custom VaultPageShow VaultPageLeave
!insertmacro MUI_PAGE_INSTFILES
# A first install of the server offers to pair a device at once, in BRUV
# Server's pairing window. The tick is hidden for anything else
# (FinishPageShow).
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Pair a device now"
!define MUI_FINISHPAGE_RUN_FUNCTION PairDeviceNow
!define MUI_PAGE_CUSTOMFUNCTION_SHOW FinishPageShow
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

## Sign hooks (uncomment when signing is set up)
#!uninstfinalize 'signtool --file "%1"'
#!finalize 'signtool --file "%1"'

Name "${BRUV_DISPLAY_NAME}"
OutFile "..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe"
InstallDir "$PROGRAMFILES64\${INFO_COMPANYNAME}\${BRUV_FOLDER_NAME}"
ShowInstDetails show

Var VaultPath
Var VaultDialog
Var VaultTextBox
Var VaultBrowseBtn
# "1" when the service was installed before this run: an update.
Var ServiceExisted

Function .onInit
   !insertmacro wails.checkArchitecture

   # Update in place: default to the folder an earlier install is in, so
   # this one replaces it (and the program its service runs) rather than
   # leaving a second copy.
   SetRegView 64
   ReadRegStr $1 HKLM "${UNINST_KEY}" "InstallLocation"
   ${If} $1 != ""
      ${If} ${FileExists} "$1\${PRODUCT_EXECUTABLE}"
      ${OrIf} ${FileExists} "$1\${BRUV_SERVER_PROGRAM}"
         StrCpy $INSTDIR $1
      ${EndIf}
   ${EndIf}

   # sc query exits 1060 when there is no such service.
   nsExec::ExecToStack 'sc query ${BRUV_SERVICE}'
   Pop $0
   Pop $1
   ${If} $0 == "0"
      StrCpy $ServiceExisted "1"
   ${EndIf}

   # An update the updater runs (silently, as SYSTEM) installs what was
   # installed before: Silent.Components, below the sections.
   ${If} ${Silent}
      Call SilentComponents
   ${EndIf}
   Call TrayChoice

   # NSIS has no $PROGRAMDATA; the service's data is there because it
   # runs as LocalSystem, whose own folders nobody would find.
   ReadEnvStr $0 "PROGRAMDATA"
   StrCpy $VaultPath "$0\${BRUV_MACHINE_FOLDER}\vault"
FunctionEnd

LangString DESC_SecDesktop ${LANG_ENGLISH} "The BRUV desktop app, with its shortcuts."
LangString DESC_SecServer ${LANG_ENGLISH} "Run BRUV Server in the background, started with the computer, so your other devices can use the vaults on this one (over a network you trust, such as a tailnet)."
LangString DESC_SecTray ${LANG_ENGLISH} "With the server and not the desktop app: BRUV Server's icon in the tray when you sign in, to start and stop it and to pair your devices. The desktop app's own icon does this when it is installed."

# StopRunningBruv ends whatever is running the programs in $INSTDIR,
# before the files are replaced: the desktop app hides to the tray when
# its window is closed, so the program stays open, as does BRUV Server's
# own icon in the tray; and a file that is open is silently not replaced.
#
# Only the program in this folder: BRUV 1.0 is bruv.exe too, and is none
# of this installer's business. The service is stopped by name first, so
# it ends in its own way; what is left is ended outright, children too
# (the programs of MCP servers).
!macro StopRunningBruv
    DetailPrint "Stopping BRUV..."
    nsExec::ExecToLog 'sc stop ${BRUV_SERVICE}'
    Pop $0
    nsExec::ExecToLog `powershell -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "Get-Process bruv, bruv-server -ErrorAction SilentlyContinue | Where-Object { $$_.Path -in @('$INSTDIR\${PRODUCT_EXECUTABLE}', '$INSTDIR\${BRUV_SERVER_PROGRAM}') } | ForEach-Object { taskkill /F /T /PID $$_.Id }"`
    Pop $0
    # Windows lets go of the file a moment after the process is gone.
    Sleep 500
!macroend

# RecordInstall says where BRUV is, for the next update, and what it is
# called in Add/Remove Programs.
!macro RecordInstall
    SetRegView 64
    WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "${BRUV_DISPLAY_NAME}"
!macroend

# ServerProgram installs BRUV Server's program, which both sections need:
# the updater's task runs it, as do the service and its tray.
!macro ServerProgram
    SetOutPath $INSTDIR
    File "/oname=${BRUV_SERVER_PROGRAM}" "${BRUV_SERVER_BUILT}"
!macroend

# --- Sections ---
#
# The desktop app section installs bruv.exe and BRUV Server's program; the
# server section, BRUV Server's program alone.

Section "Desktop app" SecDesktop
    !insertmacro wails.setShellContext
    !insertmacro StopRunningBruv
    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR
    !insertmacro wails.files
    !insertmacro ServerProgram

    CreateShortcut "$SMPROGRAMS\${BRUV_DISPLAY_NAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${BRUV_DISPLAY_NAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro wails.associateFiles
    !insertmacro wails.associateCustomProtocols

    # Let other devices connect, in its Settings, opens the app's own port
    # to the network. This lets it in on networks Windows calls private,
    # whatever port it has, so turning it on asks nothing of Windows; on a
    # public network it stays shut. Replaced, not added, so an update
    # leaves one rule.
    nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="BRUV 2"'
    Pop $0
    nsExec::ExecToLog 'netsh advfirewall firewall add rule name="BRUV 2" dir=in action=allow protocol=TCP program="$INSTDIR\${PRODUCT_EXECUTABLE}" profile=private'
    Pop $0

    !insertmacro wails.writeUninstaller
    !insertmacro RecordInstall
    WriteRegStr HKLM "${UNINST_KEY}" "Desktop" "1"
SectionEnd

Section /o "Server (in the background, started with the computer)" SecServer
    !insertmacro wails.setShellContext
    !insertmacro StopRunningBruv
    !insertmacro ServerProgram
    # Without the desktop app, an earlier install's bruv.exe (from before
    # BRUV Server had a program of its own) is what its tray's sign-in
    # entry and Start menu shortcut start, and what the updater that is
    # running this installer starts again. An update the updater runs
    # leaves those as they are ("-Tray" does nothing silently), so there
    # bruv.exe becomes a copy of BRUV Server's program, which does all
    # they ask; installed by hand, "-Tray" points them at bruv-server.exe
    # and bruv.exe goes.
    ${IfNot} ${SectionIsSelected} ${SecDesktop}
    ${AndIf} ${FileExists} "$INSTDIR\${PRODUCT_EXECUTABLE}"
        ${If} ${Silent}
            File "/oname=${PRODUCT_EXECUTABLE}" "${BRUV_SERVER_BUILT}"
        ${Else}
            Delete "$INSTDIR\${PRODUCT_EXECUTABLE}"
        ${EndIf}
    ${EndIf}
    !insertmacro wails.writeUninstaller
    !insertmacro RecordInstall

    # Without this the service runs and the port is bound, but Windows
    # Firewall drops everything from another machine and nothing says so.
    # Adding a rule that is there already fails, which is fine.
    DetailPrint "Adding a Windows Firewall rule for TCP ${BRUV_PORT}..."
    nsExec::ExecToLog 'netsh advfirewall firewall add rule name="BRUV Server 2" dir=in action=allow protocol=TCP localport=${BRUV_PORT}'
    Pop $0

    # An update installs the service again with nothing more: it keeps
    # its data, its vaults and the account it logs on as. A first install
    # is given its first vault.
    ${If} $ServiceExisted == "1"
        DetailPrint "Updating BRUV Server..."
        nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" service install -grant-signed-in'
    ${Else}
        DetailPrint "Installing BRUV Server (vault: $VaultPath)..."
        nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" service install -grant-signed-in -repo "$VaultPath"'
    ${EndIf}
    Pop $0
    ${If} $0 != "0"
        MessageBox MB_OK|MB_ICONEXCLAMATION "BRUV Server could not be installed (the program answered $0). The files are in place: install it from a terminal with$\r$\n$\r$\n  bruv-server.exe service install -repo <vault folder>"
    ${ElseIf} $ServiceExisted != "1"
        # The finish page offers to pair the first device; the tray and
        # bruv-server.exe pair do it later.
        DetailPrint "BRUV Server is installed and running."
        DetailPrint "  Vault: $VaultPath"
        DetailPrint "  On this computer: http://127.0.0.1:${BRUV_PORT}"
        DetailPrint "  Devices are paired from this computer: Pair a device, in BRUV or from its icon in the tray, or bruv-server.exe pair."
    ${EndIf}
SectionEnd

# Only a choice: what it does is in "-Tray", below, once the server has
# been started.
Section "Show BRUV Server in the tray" SecTray
SectionEnd

# Hidden (the "-"), so it always runs, after the sections above.
# StopRunningBruv stops the service in either section, but only the
# server section, which is not ticked by default, starts it again. An
# update of the desktop app alone would leave an installed service
# stopped until the computer restarts: start it. Where the server section
# ran it is running already, and sc answers 1056, which is fine.
Section "-Restart Server"
    ${If} $ServiceExisted == "1"
        DetailPrint "Starting BRUV Server..."
        nsExec::ExecToStack 'sc start ${BRUV_SERVICE}'
        Pop $0
        Pop $1
        ${If} $0 != "0"
        ${AndIf} $0 != "1056"
            DetailPrint "BRUV Server did not start (sc start answered $0): $1"
        ${EndIf}
    ${EndIf}

    # The updater: a task that runs as SYSTEM and any user may start, so
    # BRUV installs its own updates with no prompt (internal/update).
    DetailPrint "Setting up updates..."
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" update register'
    Pop $0
    ${If} $0 != "0"
        DetailPrint "Updates could not be set up (the program answered $0): BRUV will say when there is one, for you to install."
    ${EndIf}

    # The programs are replaced in place, and Explorer would go on showing the
    # icon it remembers on the shortcuts: tell it icons have changed.
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
SectionEnd

# Hidden: BRUV Server's place on this computer, for the person signed in.
# Not in an update the updater runs, as SYSTEM: nobody is signed in to
# it, and the updater starts again whatever was running.
#
# The installer runs elevated, perhaps as another administrator, so
# what is the signed-in user's is done by BRUV Server's program, which finds them
# (tray register writes their own Run key), or through Explorer, which
# runs as them (RunAsSignedIn).
Section "-Tray"
    ${If} ${Silent}
        Return
    ${EndIf}
    !insertmacro wails.setShellContext
    ${If} ${SectionIsSelected} ${SecDesktop}
        # The desktop app's own icon carries the server's items: no
        # second icon. An earlier server-only install's is undone.
        nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" tray unregister'
        Pop $0
        Delete "$SMPROGRAMS\${BRUV_TRAY_NAME}.lnk"
        # With the server too, the app uses it from its first start.
        ${If} ${SectionIsSelected} ${SecServer}
            FileOpen $0 "$INSTDIR\${BRUV_LINK_MARKER}" w
            FileWrite $0 "The desktop app uses the BRUV Server installed with it, from its first start (bruv.exe link-local-server).$\r$\n"
            FileClose $0
        ${EndIf}
    ${ElseIf} ${SectionIsSelected} ${SecServer}
        ${If} ${SectionIsSelected} ${SecTray}
            DetailPrint "Showing BRUV Server in the tray..."
            CreateShortcut "$SMPROGRAMS\${BRUV_TRAY_NAME}.lnk" "$INSTDIR\${BRUV_SERVER_PROGRAM}" "tray"
            nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" tray register'
            Pop $0
            ${If} $0 != "0"
                DetailPrint "BRUV Server's icon won't start when you sign in (the program answered $0): start it from the Start menu, ${BRUV_TRAY_NAME}."
            ${EndIf}
            Push "$SMPROGRAMS\${BRUV_TRAY_NAME}.lnk"
            Call RunAsSignedIn
        ${Else}
            nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" tray unregister'
            Pop $0
            Delete "$SMPROGRAMS\${BRUV_TRAY_NAME}.lnk"
        ${EndIf}
    ${EndIf}
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
    !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} $(DESC_SecDesktop)
    !insertmacro MUI_DESCRIPTION_TEXT ${SecServer} $(DESC_SecServer)
    !insertmacro MUI_DESCRIPTION_TEXT ${SecTray} $(DESC_SecTray)
!insertmacro MUI_FUNCTION_DESCRIPTION_END

# SilentComponents chooses the sections for a silent update: the desktop
# app if it was installed, the server alone if only the server was (an
# install from before this was recorded, with the service, counts as that).
Function SilentComponents
   SetRegView 64
   ReadRegStr $0 HKLM "${UNINST_KEY}" "InstallLocation"
   ${If} $0 == ""
      Return
   ${EndIf}
   ReadRegStr $1 HKLM "${UNINST_KEY}" "Desktop"
   ${If} $1 != "1"
   ${AndIf} $ServiceExisted == "1"
      !insertmacro UnselectSection ${SecDesktop}
      !insertmacro SelectSection ${SecServer}
   ${EndIf}
FunctionEnd

# --- The tray, the finish page ---

# TrayChoice offers "Show BRUV Server in the tray" only where it applies,
# the server without the desktop app, ticked whenever it comes to apply;
# otherwise it is unticked and can't be ticked.
Function TrayChoice
   ${If} ${SectionIsSelected} ${SecServer}
   ${AndIfNot} ${SectionIsSelected} ${SecDesktop}
      ${If} ${SectionIsReadOnly} ${SecTray}
         !insertmacro ClearSectionFlag ${SecTray} ${SF_RO}
         !insertmacro SelectSection ${SecTray}
      ${EndIf}
   ${Else}
      !insertmacro UnselectSection ${SecTray}
      !insertmacro SetSectionFlag ${SecTray} ${SF_RO}
   ${EndIf}
FunctionEnd

Function .onSelChange
   Call TrayChoice
FunctionEnd

# RunAsSignedIn opens what is on the stack (a shortcut, an address) as
# the user signed in at this screen, not elevated: Explorer, already
# running as them, opens it. Any later bruv.exe started straight from
# here would run as the administrator the installer was elevated as.
Function RunAsSignedIn
   Exch $0
   Exec '"$WINDIR\explorer.exe" "$0"'
   Pop $0
FunctionEnd

# FinishPageShow hides "Pair a device now" unless the server was
# installed for the first time.
Function FinishPageShow
   ${IfNot} ${SectionIsSelected} ${SecServer}
   ${OrIf} $ServiceExisted == "1"
      SendMessage $mui.FinishPage.Run ${BM_SETCHECK} ${BST_UNCHECKED} 0
      ShowWindow $mui.FinishPage.Run ${SW_HIDE}
   ${EndIf}
FunctionEnd

# PairDeviceNow opens BRUV Server's pairing window, through
# bruv-server.exe tray pair (it waits for a server just started, and
# knows its port), as the signed-in user: a code and a QR code for a
# phone, and Allow for the device that uses it.
Function PairDeviceNow
   CreateShortcut "$INSTDIR\Pair a device.lnk" "$INSTDIR\${BRUV_SERVER_PROGRAM}" "tray pair"
   Push "$INSTDIR\Pair a device.lnk"
   Call RunAsSignedIn
FunctionEnd

# --- The vault page ---
#
# Below the sections, because ${SecServer} only exists from the line
# that declares it.

# Shown between the folder and the install, when the server is being
# installed for the first time: which folder is its first vault. A
# folder that holds a vault is used as it is; any other becomes one.
Function VaultPageShow
   SectionGetFlags ${SecServer} $0
   IntOp $0 $0 & ${SF_SELECTED}
   ${If} $0 != ${SF_SELECTED}
   ${OrIf} $ServiceExisted == "1"
      Abort
   ${EndIf}

   !insertmacro MUI_HEADER_TEXT "The server's vault" "Choose the folder BRUV Server keeps its first vault in."

   nsDialogs::Create 1018
   Pop $VaultDialog
   ${If} $VaultDialog == error
      Abort
   ${EndIf}

   ${NSD_CreateLabel} 0 0 100% 28u "A vault is a folder that holds your cards.$\r$\n$\r$\nIf you already have one, choose it. Otherwise a new vault is made in the folder below."
   Pop $0

   ${NSD_CreateText} 0 36u 80% 14u "$VaultPath"
   Pop $VaultTextBox

   ${NSD_CreateButton} 82% 36u 18% 14u "Browse..."
   Pop $VaultBrowseBtn
   ${NSD_OnClick} $VaultBrowseBtn VaultBrowse

   ${NSD_CreateLabel} 0 56u 100% 24u "More vaults can be added later, in the app or with: bruv-server.exe repo add <folder>"
   Pop $0

   nsDialogs::Show
FunctionEnd

Function VaultBrowse
   nsDialogs::SelectFolderDialog "Choose the vault's folder" "$VaultPath"
   Pop $0
   ${If} $0 != error
      ${NSD_SetText} $VaultTextBox "$0"
   ${EndIf}
FunctionEnd

Function VaultPageLeave
   ${NSD_GetText} $VaultTextBox $VaultPath
   ${If} $VaultPath == ""
      ReadEnvStr $0 "PROGRAMDATA"
      StrCpy $VaultPath "$0\${BRUV_MACHINE_FOLDER}\vault"
   ${EndIf}
FunctionEnd

# --- Uninstall ---

Section "uninstall"
    !insertmacro wails.setShellContext

    # No more updates: the updater's task goes.
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" update unregister'
    Pop $0

    # Neither BRUV Server's icon nor the app starts at sign-in any more
    # (for the user signed in; it does nothing where neither did).
    # StopRunningBruv, below, ends one that is running.
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" tray unregister'
    Pop $0

    # Stops and removes the service if there is one; with none it says so
    # and nothing is lost. Its data folder and the vaults are left alone.
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" service uninstall'
    Pop $0

    # The desktop app may be in the tray, holding the program open.
    !insertmacro StopRunningBruv

    # Nothing of the user's is removed: the data folder (settings, the
    # list of vaults, the window's own browser profile) and the vaults
    # stay. In particular %APPDATA%\bruv.exe is not touched: that is BRUV
    # 1.0's browser profile, not this program's.
    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${BRUV_DISPLAY_NAME}.lnk"
    Delete "$DESKTOP\${BRUV_DISPLAY_NAME}.lnk"
    Delete "$SMPROGRAMS\${BRUV_TRAY_NAME}.lnk"

    nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="BRUV Server 2"'
    Pop $0
    nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="BRUV 2"'
    Pop $0

    !insertmacro wails.unassociateFiles
    !insertmacro wails.unassociateCustomProtocols

    !insertmacro wails.deleteUninstaller
SectionEnd
