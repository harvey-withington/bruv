####
## What BRUV's two installers share (decision 0012): project.nsi, the
## desktop app's, per user; server.nsi, BRUV Server's, for every user.
## Included after wails_tools.nsh, which each defines its key and level for.
####

# BRUV 2.0 installs beside BRUV 1.0, not over it: its own folders, its
# own entries in Add/Remove Programs, its own shortcuts and its own service
# (internal/daemon). Both programs are called bruv.exe, so nothing here
# may act on "bruv.exe" by name alone.
!define BRUV_DISPLAY_NAME "BRUV 2"
!define BRUV_FOLDER_NAME "BRUV 2"
!define BRUV_SERVICE "BRUV-Server-2"
# Where the service keeps its data, under %PROGRAMDATA% (internal/daemon).
!define BRUV_MACHINE_FOLDER "bruv-2"
!define BRUV_PORT "9870"
# BRUV Server's name, and its entry in the Start menu for its icon in the
# tray (internal/servertray).
!define BRUV_SERVER_NAME "BRUV Server 2"
# BRUV Server's program, and where the release build leaves it.
!define BRUV_SERVER_PROGRAM "bruv-server.exe"
!define BRUV_SERVER_BUILT "..\..\server\bruv-server.exe"
# What the desktop app is called in the user's Run key (internal/signin),
# when it starts at sign-in.
!define BRUV_RUN_VALUE "BRUV 2"
!define BRUV_RUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define BRUV_UNINSTALL_ROOT "Software\Microsoft\Windows\CurrentVersion\Uninstall"
# The all-users install earlier installers made, of the desktop app, the
# server or both, in Program Files. BRUV Server's installer takes it over.
!define BRUV_MACHINE_KEY "${BRUV_UNINSTALL_ROOT}\BRUV-2"

# The version information for this two must consist of 4 parts
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

# Enable HiDPI support. https://nsis.sourceforge.io/Reference/ManifestDPIAware
ManifestDPIAware true

!include "MUI2.nsh"
!include "LogicLib.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_FINISHPAGE_NOAUTOCLOSE
!define MUI_ABORTWARNING

## Sign hooks (uncomment when signing is set up)
#!uninstfinalize 'signtool --file "%1"'
#!finalize 'signtool --file "%1"'

ShowInstDetails show

# StopPrograms ends whatever is running the programs NAMES (quoted and
# comma separated, for PowerShell) in $INSTDIR, and what they started (the
# programs of MCP servers, the CLIs), before the files are replaced: the
# desktop app hides to the tray when its window is closed, so it stays
# open, as does BRUV Server's own icon in the tray; and a file that is open
# can't be replaced. Only the programs in this folder: BRUV 1.0 is bruv.exe
# too, and is none of this installer's business.
#
# The path is asked of Windows (CIM), not of Get-Process: this installer is
# a 32-bit program, so its PowerShell is too, and that can't read where a
# 64-bit process runs from. The updater (bruv-updater.exe, internal/update)
# is spared: a desktop app installed per user starts it itself, and it is
# what is running this installer.
!macro StopPrograms NAMES
    nsExec::ExecToLog `powershell -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "$$a = Get-CimInstance Win32_Process; foreach ($$b in $$a) { if ($$b.ExecutablePath -in @(${NAMES})) { $$a | Where-Object { $$_.ParentProcessId -eq $$b.ProcessId -and $$_.CreationDate -ge $$b.CreationDate -and $$_.Name -ne 'bruv-updater.exe' } | ForEach-Object { taskkill /F /T /PID $$_.ProcessId }; taskkill /F /PID $$b.ProcessId } }"`
    Pop $0
    # Windows lets go of the file a moment after the process is gone.
    Sleep 1000
!macroend

# Installed stops the install, with an exit code the updater reports, when
# the File before it couldn't replace its program: run silently, the
# installer would otherwise go on and say it had worked. ClearErrors goes
# before that File.
!macro Installed PROGRAM
    ${If} ${Errors}
        DetailPrint "Couldn't replace ${PROGRAM}: is it still running?"
        SetErrorLevel 4
        Abort
    ${EndIf}
!macroend

# RefreshIcons: the programs are replaced in place, and Explorer would go
# on showing the icon it remembers on the shortcuts.
!macro RefreshIcons
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
!macroend
