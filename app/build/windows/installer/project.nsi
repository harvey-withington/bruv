Unicode true

####
## The desktop app's installer, built by `wails build -nsis` (npm run
## release): bruv-amd64-installer.exe. BRUV Server has an installer of its
## own, server.nsi (decision 0012).
##
## It installs for the user running it, in their own folder, and never
## asks for an administrator: its entry in Add/Remove Programs, its
## shortcuts and its sign-in entry are theirs. So the app installs its own
## updates, as them, by running this installer silently (internal/update).
## It adds no firewall rule: Windows asks the first time the app lets
## other devices connect.
##
## Wails fills in the INFO_* values and its macros from wails.json, in
## "wails_tools.nsh" beside this file (generated, not in git). To work on
## the installer alone, build once with -nsis so that file exists, then:
## > makensis -DARG_WAILS_AMD64_BINARY=..\..\bin\bruv.exe project.nsi
####

!define UNINST_KEY_NAME "BRUV-2"
!define REQUEST_EXECUTION_LEVEL "user"
!include "wails_tools.nsh"
!include "common.nsh"

VIAddVersionKey "FileDescription" "${BRUV_DISPLAY_NAME} Installer"

# --- Pages ---

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"
!define MUI_FINISHPAGE_RUN_TEXT "Start ${BRUV_DISPLAY_NAME}"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Name "${BRUV_DISPLAY_NAME}"
OutFile "..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe"
InstallDir "$LOCALAPPDATA\Programs\${BRUV_FOLDER_NAME}"

# The command the user's sign-in entry had, where it had one: it is
# pointed at this install once an all-users one is gone.
Var StartsAtSignIn

Function .onInit
   !insertmacro wails.checkArchitecture

   # An all-users install's updater (from before this installer was per
   # user) runs the newest release's installer silently, as SYSTEM: this
   # one, which would install for SYSTEM. It is told no, and says so.
   UserInfo::GetName
   Pop $0
   ${If} $0 == "SYSTEM"
      ${IfNot} ${Silent}
         MessageBox MB_OK|MB_ICONSTOP "This installer installs BRUV for you, as you: run it signed in as yourself. BRUV Server installs with bruv-server-amd64-installer.exe."
      ${EndIf}
      SetErrorLevel 3
      Quit
   ${EndIf}

   # Update in place: the folder an earlier install is in.
   ReadRegStr $1 HKCU "${UNINST_KEY}" "InstallLocation"
   ${If} $1 != ""
   ${AndIf} ${FileExists} "$1\${PRODUCT_EXECUTABLE}"
      StrCpy $INSTDIR $1
   ${EndIf}

   ReadRegStr $StartsAtSignIn HKCU "${BRUV_RUN_KEY}" "${BRUV_RUN_VALUE}"
   ${IfNot} ${Silent}
      Call OfferToRemoveMachineInstall
   ${EndIf}
FunctionEnd

Section "BRUV"
    !insertmacro wails.setShellContext
    DetailPrint "Stopping BRUV..."
    !insertmacro StopPrograms "'$INSTDIR\${PRODUCT_EXECUTABLE}'"
    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR
    ClearErrors
    !insertmacro wails.files
    !insertmacro Installed "${PRODUCT_EXECUTABLE}"

    CreateShortcut "$SMPROGRAMS\${BRUV_DISPLAY_NAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${BRUV_DISPLAY_NAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro wails.associateFiles
    !insertmacro wails.associateCustomProtocols

    # Starting at sign-in, where it did, starts this install.
    ${If} $StartsAtSignIn != ""
        WriteRegStr HKCU "${BRUV_RUN_KEY}" "${BRUV_RUN_VALUE}" '"$INSTDIR\${PRODUCT_EXECUTABLE}" --tray'
    ${EndIf}

    WriteUninstaller "$INSTDIR\uninstall.exe"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "${BRUV_DISPLAY_NAME}"
    WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "${INFO_COMPANYNAME}"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${INFO_PRODUCTVERSION}"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" "$\"$INSTDIR\uninstall.exe$\""
    WriteRegStr HKCU "${UNINST_KEY}" "QuietUninstallString" "$\"$INSTDIR\uninstall.exe$\" /S"
    WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1
    ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
    IntFmt $0 "0x%08X" $0
    WriteRegDWORD HKCU "${UNINST_KEY}" "EstimatedSize" "$0"

    !insertmacro RefreshIcons
SectionEnd

# OfferToRemoveMachineInstall: an earlier installer put BRUV 2's desktop
# app in Program Files, for every user. Two copies would each start at
# sign-in and each update, so it is offered for removal, which Windows
# asks an administrator for. With BRUV Server there too it is left:
# BRUV Server's own installer removes the desktop app and keeps the server.
Function OfferToRemoveMachineInstall
   SetRegView 64
   ReadRegStr $1 HKLM "${BRUV_MACHINE_KEY}" "InstallLocation"
   SetRegView lastused
   ${If} $1 == ""
   ${OrIfNot} ${FileExists} "$1\${PRODUCT_EXECUTABLE}"
      Return
   ${EndIf}
   nsExec::ExecToStack 'sc query ${BRUV_SERVICE}'
   Pop $0
   Pop $2
   ${If} $0 == "0"
      MessageBox MB_YESNO|MB_ICONINFORMATION "BRUV 2 is also installed for all users, with BRUV Server, in $1.$\r$\n$\r$\nTo keep the server and remove that copy of the desktop app, run BRUV Server's installer (bruv-server-amd64-installer.exe) as well.$\r$\n$\r$\nInstall BRUV for you now?" IDYES done
      Quit
   ${EndIf}
   MessageBox MB_YESNO|MB_ICONQUESTION "BRUV 2 is installed for all users in $1, from an earlier installer. BRUV now installs for each user, so that copy isn't needed.$\r$\n$\r$\nRemove it? Windows will ask for permission. Your vaults and settings are kept." IDNO done
   ExecShellWait "runas" "$1\uninstall.exe" "/S"
   # The uninstaller hands over to a copy of itself and returns at once:
   # wait for the program to go, a minute at most.
   StrCpy $2 0
   ${DoWhile} ${FileExists} "$1\${PRODUCT_EXECUTABLE}"
      ${If} $2 >= 120
         MessageBox MB_OK|MB_ICONEXCLAMATION "The all-users copy in $1 wasn't removed. Remove BRUV 2 from Settings, Apps, when you can."
         Goto done
      ${EndIf}
      Sleep 500
      IntOp $2 $2 + 1
   ${Loop}
   done:
FunctionEnd

# --- Uninstall ---

Section "uninstall"
    !insertmacro wails.setShellContext
    # The app may be in the tray, holding the program open.
    !insertmacro StopPrograms "'$INSTDIR\${PRODUCT_EXECUTABLE}'"

    # It no longer starts at sign-in, where it did from here.
    ReadRegStr $0 HKCU "${BRUV_RUN_KEY}" "${BRUV_RUN_VALUE}"
    StrCpy $1 '"$INSTDIR\${PRODUCT_EXECUTABLE}"'
    StrLen $2 $1
    StrCpy $0 $0 $2
    ${If} $0 == $1
        DeleteRegValue HKCU "${BRUV_RUN_KEY}" "${BRUV_RUN_VALUE}"
    ${EndIf}

    # Nothing of the user's is removed: the data folder (settings, the
    # list of vaults, the window's own browser profile) and the vaults
    # stay. In particular %APPDATA%\bruv.exe is not touched: that is BRUV
    # 1.0's browser profile, not this program's.
    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${BRUV_DISPLAY_NAME}.lnk"
    Delete "$DESKTOP\${BRUV_DISPLAY_NAME}.lnk"

    !insertmacro wails.unassociateFiles
    !insertmacro wails.unassociateCustomProtocols

    DeleteRegKey HKCU "${UNINST_KEY}"
SectionEnd
