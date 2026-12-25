Unicode true

####
## BRUV Server's installer: bruv-server-amd64-installer.exe, built by
## scripts/release.mjs with makensis after `wails build -nsis` has written
## wails_tools.nsh. The desktop app has an installer of its own,
## project.nsi (decision 0012).
##
## It installs for every user, as an administrator: BRUV Server's program
## (bruv-server.exe, which scripts/release.mjs builds into build\server)
## in Program Files, the service, its firewall rule, its icon in the tray,
## and the task that installs its updates as SYSTEM (internal/update).
## By hand:
## > makensis -DARG_WAILS_AMD64_BINARY=..\..\bin\bruv.exe server.nsi
####

!define UNINST_KEY_NAME "BRUV-Server-2"
!include "wails_tools.nsh"
!include "common.nsh"
!include "nsDialogs.nsh"
!include "Sections.nsh"

VIAddVersionKey "FileDescription" "${BRUV_SERVER_NAME} Installer"

# --- Pages ---
#
# The components page is for the icon in the tray. The vault page is for
# a first install only, as is the finish page's offer to pair a device.

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
Page custom VaultPageShow VaultPageLeave
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Pair a device now"
!define MUI_FINISHPAGE_RUN_FUNCTION PairDeviceNow
!define MUI_PAGE_CUSTOMFUNCTION_SHOW FinishPageShow
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Name "${BRUV_SERVER_NAME}"
OutFile "..\..\bin\${INFO_PROJECTNAME}-server-${ARCH}-installer.exe"
InstallDir "$PROGRAMFILES64\${INFO_COMPANYNAME}\${BRUV_FOLDER_NAME}"

Var VaultPath
Var VaultDialog
Var VaultTextBox
Var VaultBrowseBtn
# "1" when the service was installed before this run: an update.
Var ServiceExisted
# "1" when this takes over an all-users install an earlier installer made.
Var TakesOver
# "1" when that install had the desktop app, which goes.
Var HadDesktop

Function .onInit
   !insertmacro wails.checkArchitecture

   # Update in place: the folder this installer, or an earlier one that
   # installed the desktop app and the server together, installed to.
   # The same folder keeps the program the service runs where it was.
   SetRegView 64
   ReadRegStr $1 HKLM "${UNINST_KEY}" "InstallLocation"
   ${If} $1 == ""
      ReadRegStr $1 HKLM "${BRUV_MACHINE_KEY}" "InstallLocation"
      ${If} $1 != ""
         StrCpy $TakesOver "1"
         ReadRegStr $HadDesktop HKLM "${BRUV_MACHINE_KEY}" "Desktop"
      ${EndIf}
   ${EndIf}
   ${If} $1 != ""
   ${AndIf} ${FileExists} "$1\*.exe"
      StrCpy $INSTDIR $1
   ${EndIf}

   # sc query exits 1060 when there is no such service.
   nsExec::ExecToStack 'sc query ${BRUV_SERVICE}'
   Pop $0
   Pop $1
   ${If} $0 == "0"
      StrCpy $ServiceExisted "1"
   ${EndIf}

   # NSIS has no $PROGRAMDATA; the service's data is there because it
   # runs as LocalSystem, whose own folders nobody would find.
   ReadEnvStr $0 "PROGRAMDATA"
   StrCpy $VaultPath "$0\${BRUV_MACHINE_FOLDER}\vault"
FunctionEnd

LangString DESC_SecServer ${LANG_ENGLISH} "BRUV Server in the background, started with the computer, so your other devices can use the vaults on this one (over a network you trust, such as a tailnet)."
LangString DESC_SecTray ${LANG_ENGLISH} "BRUV Server's icon in the tray when you sign in, to start and stop it and to pair your devices. Not needed with the desktop app on this computer: its icon does this too."

# --- Sections ---

Section "BRUV Server" SecServer
    SectionIn RO
    SetShellVarContext all
    DetailPrint "Stopping BRUV Server..."
    nsExec::ExecToLog 'sc stop ${BRUV_SERVICE}'
    Pop $0
    !insertmacro StopPrograms "'$INSTDIR\${PRODUCT_EXECUTABLE}', '$INSTDIR\${BRUV_SERVER_PROGRAM}'"

    SetOutPath $INSTDIR
    ClearErrors
    File "/oname=${BRUV_SERVER_PROGRAM}" "${BRUV_SERVER_BUILT}"
    ${If} ${Errors}
        # The server that was there goes on running.
        nsExec::ExecToLog 'sc start ${BRUV_SERVICE}'
        Pop $0
        SetErrors
    ${EndIf}
    !insertmacro Installed "${BRUV_SERVER_PROGRAM}"

    # Without this the service runs and the port is bound, but Windows
    # Firewall drops everything from another machine and nothing says so.
    # Replaced, not added, so an update leaves one rule.
    DetailPrint "Letting TCP ${BRUV_PORT} through Windows Firewall..."
    nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="${BRUV_SERVER_NAME}"'
    Pop $0
    nsExec::ExecToLog 'netsh advfirewall firewall add rule name="${BRUV_SERVER_NAME}" dir=in action=allow protocol=TCP localport=${BRUV_PORT}'
    Pop $0

    # An update installs the service again with nothing more: it keeps
    # its data, its vaults and the account it logs on as, and runs this
    # program from now on. A first install is given its first vault.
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
        DetailPrint "BRUV Server is installed and running."
        DetailPrint "  Vault: $VaultPath"
        DetailPrint "  On this computer: http://127.0.0.1:${BRUV_PORT}"
        DetailPrint "  Devices are paired from this computer: Pair a device, in BRUV or from its icon in the tray, or bruv-server.exe pair."
    ${EndIf}

    Call TakeOverMachineInstall

    # The updater: a task that runs as SYSTEM and any user may start, so
    # BRUV Server installs its own updates with no prompt.
    DetailPrint "Setting up updates..."
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" update register'
    Pop $0
    ${If} $0 != "0"
        DetailPrint "Updates could not be set up (the program answered $0): BRUV will say when there is one, for you to install."
    ${EndIf}

    WriteUninstaller "$INSTDIR\uninstall.exe"
    SetRegView 64
    WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "${BRUV_SERVER_NAME}"
    WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "${INFO_COMPANYNAME}"
    WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${INFO_PRODUCTVERSION}"
    WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${BRUV_SERVER_PROGRAM}"
    WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" "$\"$INSTDIR\uninstall.exe$\""
    WriteRegStr HKLM "${UNINST_KEY}" "QuietUninstallString" "$\"$INSTDIR\uninstall.exe$\" /S"
    WriteRegDWORD HKLM "${UNINST_KEY}" "NoModify" 1
    WriteRegDWORD HKLM "${UNINST_KEY}" "NoRepair" 1
    ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
    IntFmt $0 "0x%08X" $0
    WriteRegDWORD HKLM "${UNINST_KEY}" "EstimatedSize" "$0"

    !insertmacro RefreshIcons
SectionEnd

# Only a choice: what it does is in "-Tray", below.
Section "Show BRUV Server in the tray" SecTray
SectionEnd

# Hidden: BRUV Server's icon in the tray, for the person signed in. Not in
# an update the updater runs, as SYSTEM: nobody is signed in to it, and
# the updater starts again whatever was running.
#
# The installer runs elevated, perhaps as another administrator, so what
# is the signed-in user's is done by BRUV Server's program, which finds
# them (tray register writes their own Run key), or through Explorer,
# which runs as them (RunAsSignedIn).
Section "-Tray"
    ${If} ${Silent}
        Return
    ${EndIf}
    SetShellVarContext all
    ${If} ${SectionIsSelected} ${SecTray}
        DetailPrint "Showing BRUV Server in the tray..."
        CreateShortcut "$SMPROGRAMS\${BRUV_SERVER_NAME}.lnk" "$INSTDIR\${BRUV_SERVER_PROGRAM}" "tray"
        nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" tray register'
        Pop $0
        ${If} $0 != "0"
            DetailPrint "BRUV Server's icon won't start when you sign in (the program answered $0): start it from the Start menu, ${BRUV_SERVER_NAME}."
        ${EndIf}
        Push "$SMPROGRAMS\${BRUV_SERVER_NAME}.lnk"
        Call RunAsSignedIn
    ${Else}
        nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" tray unregister'
        Pop $0
        Delete "$SMPROGRAMS\${BRUV_SERVER_NAME}.lnk"
    ${EndIf}
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
    !insertmacro MUI_DESCRIPTION_TEXT ${SecServer} $(DESC_SecServer)
    !insertmacro MUI_DESCRIPTION_TEXT ${SecTray} $(DESC_SecTray)
!insertmacro MUI_FUNCTION_DESCRIPTION_END

# TakeOverMachineInstall makes an all-users install from an earlier
# installer this one's: its entry in Add/Remove Programs goes (this
# installer's replaces it), and so does the desktop app it carried, which
# installs per user now. BRUV.exe, run by the service there before, is
# not run by it now (service install has it run bruv-server.exe).
#
# Where that install had no desktop app, its bruv.exe was BRUV Server's
# program from before it had one of its own, which its tray's sign-in
# entry may still start: installed by hand, "-Tray" points that at
# bruv-server.exe; an update the updater runs leaves it, so there
# bruv.exe stays, as a copy of BRUV Server's program.
Function TakeOverMachineInstall
   ${If} $TakesOver != "1"
      Return
   ${EndIf}
   ${If} $HadDesktop != "1"
   ${AndIf} ${Silent}
      ${If} ${FileExists} "$INSTDIR\${PRODUCT_EXECUTABLE}"
         File "/oname=${PRODUCT_EXECUTABLE}" "${BRUV_SERVER_BUILT}"
      ${EndIf}
   ${Else}
      ${If} $HadDesktop == "1"
         DetailPrint "Removing the all-users desktop app (BRUV now installs it for each user)..."
      ${EndIf}
      Delete "$INSTDIR\${PRODUCT_EXECUTABLE}"
      Delete "$SMPROGRAMS\${BRUV_DISPLAY_NAME}.lnk"
      Delete "$DESKTOP\${BRUV_DISPLAY_NAME}.lnk"
      Delete "$INSTDIR\use-local-server"
      nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="${BRUV_DISPLAY_NAME}"'
      Pop $0
   ${EndIf}
   SetRegView 64
   DeleteRegKey HKLM "${BRUV_MACHINE_KEY}"
FunctionEnd

# --- The tray, the finish page ---

# RunAsSignedIn opens what is on the stack (a shortcut, an address) as
# the user signed in at this screen, not elevated: Explorer, already
# running as them, opens it. Any later program started straight from
# here would run as the administrator the installer was elevated as.
Function RunAsSignedIn
   Exch $0
   Exec '"$WINDIR\explorer.exe" "$0"'
   Pop $0
FunctionEnd

# FinishPageShow hides "Pair a device now" unless the server was
# installed for the first time.
Function FinishPageShow
   ${If} $ServiceExisted == "1"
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

# Shown between the folder and the install, when the server is being
# installed for the first time: which folder is its first vault. A
# folder that holds a vault is used as it is; any other becomes one.
Function VaultPageShow
   ${If} $ServiceExisted == "1"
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
    SetShellVarContext all

    # No more updates: the updater's task goes.
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" update unregister'
    Pop $0

    # BRUV Server's icon no longer starts at sign-in (for the user signed
    # in). StopPrograms, below, ends one that is running.
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" tray unregister'
    Pop $0

    # Stops and removes the service. Its data folder and the vaults are
    # left alone.
    nsExec::ExecToLog '"$INSTDIR\${BRUV_SERVER_PROGRAM}" service uninstall'
    Pop $0

    !insertmacro StopPrograms "'$INSTDIR\${PRODUCT_EXECUTABLE}', '$INSTDIR\${BRUV_SERVER_PROGRAM}'"
    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${BRUV_SERVER_NAME}.lnk"

    nsExec::ExecToLog 'netsh advfirewall firewall delete rule name="${BRUV_SERVER_NAME}"'
    Pop $0

    SetRegView 64
    DeleteRegKey HKLM "${UNINST_KEY}"
SectionEnd
