; Instalador de Club25 Emisor para Windows (NSIS 3, Unicode).
;
; Un solo .exe que instala todo lo necesario para emitir:
;   club25-emisor.exe   el programa (Wails)
;   ffmpeg.exe          el que codifica y envía (el programa lo busca junto a él)
;   LEEME.txt           pasos y licencia de ffmpeg
;   puente-jazler.exe   OPCIONAL (componente «Puente Jazler», solo en la PC donde está Jazler):
;                       publica en la red local lo que suena en Jazler para un emisor en otra PC.
;                       Arranca con Windows y pide una vez (UAC) abrir su puerto en el firewall.
;
; Se instala POR USUARIO en %LOCALAPPDATA%\Programs\Club25 Emisor, sin pedir administrador:
; así la actualización automática del programa puede cambiar su propio .exe (en Archivos de
; programa no tendría permiso). Crea accesos en el escritorio y en el menú Inicio, y un
; desinstalador en «Aplicaciones instaladas». La configuración (%APPDATA%\Club25 Emisor) no se toca.
;
; No se compila a mano: use scripts/instalador.sh (Linux, con Docker) o
;   makensis -DVERSION=1.6.0 -DEXE=ruta\club25-emisor.exe -DFFMPEG=ruta\ffmpeg.exe
;            -DPUENTE=ruta\puente-jazler.exe -DOUT=ruta\Club25Emisor-Instalador-1.6.0.exe scripts\instalador.nsi
Unicode true
SetCompressor /SOLID lzma
ManifestDPIAware true

!ifndef VERSION | EXE | FFMPEG | OUT | PUENTE
  !error "Faltan -DVERSION, -DEXE, -DFFMPEG, -DPUENTE y -DOUT (use scripts/instalador.sh)"
!endif
!ifndef ICON
  !define ICON "..\build\windows\icon.ico"
!endif
!ifndef LEEME
  !define LEEME "LEEME-instalador.txt"
!endif

!define APP     "Club25 Emisor"
!define APPEXE  "club25-emisor.exe"
!define UNINST  "Software\Microsoft\Windows\CurrentVersion\Uninstall\Club25Emisor"
!define RUNKEY  "Software\Microsoft\Windows\CurrentVersion\Run"
!define PUENTE_APP "Puente Jazler"
!define PUENTE_EXE "puente-jazler.exe"
!define PUENTE_PORT 8765

Name "${APP} ${VERSION}"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\${APP}"
InstallDirRegKey HKCU "${UNINST}" "InstallLocation"
RequestExecutionLevel user
BrandingText "${APP} ${VERSION}"

VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=0 "ProductName" "${APP}"
VIAddVersionKey /LANG=0 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=0 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=0 "FileDescription" "Instalador de ${APP}"
VIAddVersionKey /LANG=0 "CompanyName" "Radio Club 25"
VIAddVersionKey /LANG=0 "LegalCopyright" "Radio Club 25"

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"
!include "Sections.nsh"

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "Instalar ${APP} ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Este asistente instala ${APP}, el programa para enviar la señal en vivo de la radio y la TV.$\r$\n$\r$\nTrae todo lo necesario (también ffmpeg). No necesita permisos de administrador.$\r$\n$\r$\nSi el programa está abierto y emitiendo, se cerrará para actualizarlo.$\r$\n$\r$\nPulse Siguiente para continuar."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION AbrirAlTerminar
!define MUI_FINISHPAGE_RUN_TEXT "Abrir ${APP} ahora"
!define MUI_FINISHPAGE_SHOWREADME "$INSTDIR\LEEME.txt"
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Ver los pasos para empezar a emitir"
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED

!insertmacro MUI_PAGE_WELCOME
!define MUI_COMPONENTSPAGE_SMALLDESC
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"

; Cierra el programa si está abierto (si no, Windows no deja cambiar el .exe).
; taskkill sin /F le pide cerrarse; si sigue, se fuerza.
!macro CerrarPrograma
  nsExec::Exec 'taskkill /IM ${APPEXE}'
  Pop $0
  Sleep 1500
  nsExec::Exec 'taskkill /F /IM ${APPEXE}'
  Pop $0
  nsExec::Exec 'taskkill /F /IM emisor-consola.exe'
  Pop $0
  Sleep 500
!macroend

!macro CerrarPuente
  nsExec::Exec 'taskkill /F /IM ${PUENTE_EXE}'
  Pop $0
  Sleep 300
!macroend


Section "Club25 Emisor" SecMain
  !insertmacro CerrarPrograma
  SetOutPath "$INSTDIR"
  SetOverwrite on
  File "/oname=${APPEXE}" "${EXE}"
  File "/oname=ffmpeg.exe" "${FFMPEG}"
  File "/oname=LEEME.txt" "${LEEME}"
  WriteUninstaller "$INSTDIR\Desinstalar.exe"

  CreateShortCut "$DESKTOP\${APP}.lnk" "$INSTDIR\${APPEXE}" "" "$INSTDIR\${APPEXE}" 0
  CreateDirectory "$SMPROGRAMS\${APP}"
  CreateShortCut "$SMPROGRAMS\${APP}\${APP}.lnk" "$INSTDIR\${APPEXE}" "" "$INSTDIR\${APPEXE}" 0
  CreateShortCut "$SMPROGRAMS\${APP}\Desinstalar ${APP}.lnk" "$INSTDIR\Desinstalar.exe"

  ; «Iniciar con Windows» apunta al .exe: si ya estaba activado desde otra carpeta, se corrige.
  ReadRegStr $0 HKCU "${RUNKEY}" "${APP}"
  ${If} $0 != ""
    WriteRegStr HKCU "${RUNKEY}" "${APP}" '"$INSTDIR\${APPEXE}" --autoarranque'
  ${EndIf}

  WriteRegStr   HKCU "${UNINST}" "DisplayName" "${APP}"
  WriteRegStr   HKCU "${UNINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr   HKCU "${UNINST}" "Publisher" "Radio Club 25"
  WriteRegStr   HKCU "${UNINST}" "DisplayIcon" "$INSTDIR\${APPEXE}"
  WriteRegStr   HKCU "${UNINST}" "InstallLocation" "$INSTDIR"
  WriteRegStr   HKCU "${UNINST}" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
  WriteRegDWORD HKCU "${UNINST}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST}" "NoRepair" 1
SectionEnd

; Solo en la PC donde está Jazler, cuando el emisor está en OTRA PC.
Section /o "Puente Jazler (solo en la PC de Jazler)" SecPuente
  !insertmacro CerrarPuente
  SetOutPath "$INSTDIR"
  SetOverwrite on
  File "/oname=${PUENTE_EXE}" "${PUENTE}"
  File "/oname=LEEME.txt" "${LEEME}"
  WriteUninstaller "$INSTDIR\Desinstalar.exe"
  CreateDirectory "$SMPROGRAMS\${APP}"
  CreateShortCut "$SMPROGRAMS\${APP}\${PUENTE_APP} (estado).lnk" "$INSTDIR\${PUENTE_EXE}" "-abrir"
  CreateShortCut "$SMPROGRAMS\${APP}\Desinstalar ${APP}.lnk" "$INSTDIR\Desinstalar.exe"
  WriteRegStr HKCU "${RUNKEY}" "${PUENTE_APP}" '"$INSTDIR\${PUENTE_EXE}"'

  ; Firewall: abrir el puerto solo en redes privadas (la red local de la radio). Necesita
  ; administrador: Windows pide confirmación (UAC) una vez. Si se rechaza, Windows lo
  ; volverá a preguntar cuando el puente arranque.
  MessageBox MB_OK|MB_ICONINFORMATION "Puente Jazler necesita permiso del firewall de Windows para que el emisor de otra PC lo lea (puerto ${PUENTE_PORT}, solo red privada).$\r$\n$\r$\nAcepte la ventana de Windows que aparece a continuación." /SD IDOK
  ExecShellWait "runas" "$SYSDIR\netsh.exe" 'advfirewall firewall delete rule name="${PUENTE_APP}"' SW_HIDE
  ExecShellWait "runas" "$SYSDIR\netsh.exe" 'advfirewall firewall add rule name="${PUENTE_APP}" dir=in action=allow protocol=TCP localport=${PUENTE_PORT} profile=private,domain program="$INSTDIR\${PUENTE_EXE}"' SW_HIDE

  ${IfNot} ${SectionIsSelected} ${SecMain}
    WriteRegStr   HKCU "${UNINST}" "DisplayName" "${APP} (${PUENTE_APP})"
    WriteRegStr   HKCU "${UNINST}" "DisplayVersion" "${VERSION}"
    WriteRegStr   HKCU "${UNINST}" "Publisher" "Radio Club 25"
    WriteRegStr   HKCU "${UNINST}" "InstallLocation" "$INSTDIR"
    WriteRegStr   HKCU "${UNINST}" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
    WriteRegDWORD HKCU "${UNINST}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINST}" "NoRepair" 1
  ${EndIf}
  Exec '"$INSTDIR\${PUENTE_EXE}"'
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain} "El programa que envía la radio y la TV (con ffmpeg). Desmárquelo en la PC de Jazler si allí no se emite."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecPuente} "Solo en la PC donde está Jazler, cuando el emisor está en otra PC: publica en la red local lo que suena. Arranca con Windows."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

; Al terminar: abre el emisor (si se instaló) o la página de estado del puente.
Function AbrirAlTerminar
  ${If} ${SectionIsSelected} ${SecMain}
    Exec '"$INSTDIR\${APPEXE}"'
  ${ElseIf} ${SectionIsSelected} ${SecPuente}
    Exec '"$INSTDIR\${PUENTE_EXE}" -abrir'
  ${EndIf}
FunctionEnd

Function .onSelChange
  ${IfNot} ${SectionIsSelected} ${SecMain}
  ${AndIfNot} ${SectionIsSelected} ${SecPuente}
    !insertmacro SelectSection ${SecMain}
  ${EndIf}
FunctionEnd

Section "Uninstall"
  !insertmacro CerrarPrograma
  !insertmacro CerrarPuente
  ${If} ${FileExists} "$INSTDIR\${PUENTE_EXE}"
    ExecShellWait "runas" "$SYSDIR\netsh.exe" 'advfirewall firewall delete rule name="${PUENTE_APP}"' SW_HIDE
  ${EndIf}
  Delete "$INSTDIR\${PUENTE_EXE}"
  Delete "$SMPROGRAMS\${APP}\${PUENTE_APP} (estado).lnk"
  DeleteRegValue HKCU "${RUNKEY}" "${PUENTE_APP}"
  Delete "$INSTDIR\${APPEXE}"
  Delete "$INSTDIR\${APPEXE}.old"
  Delete "$INSTDIR\ffmpeg.exe"
  Delete "$INSTDIR\LEEME.txt"
  Delete "$INSTDIR\Desinstalar.exe"
  RMDir  "$INSTDIR"
  Delete "$DESKTOP\${APP}.lnk"
  Delete "$SMPROGRAMS\${APP}\${APP}.lnk"
  Delete "$SMPROGRAMS\${APP}\Desinstalar ${APP}.lnk"
  RMDir  "$SMPROGRAMS\${APP}"
  DeleteRegValue HKCU "${RUNKEY}" "${APP}"
  DeleteRegKey HKCU "${UNINST}"
SectionEnd
