#!/usr/bin/env bash
# Instalator kscheck v2.0.0 (CLI + TUI + Qt6/QML GUI dla KDE Plasma / Wayland / CachyOS)
set -euo pipefail

RAW_BASE="https://raw.githubusercontent.com/RedPands2221/kscheck/main"
BIN_DIR="${HOME}/.local/bin"
DATA_ROOT="${XDG_DATA_HOME:-${HOME}/.local/share}"
APP_DIR="${DATA_ROOT}/kscheck"
ICON_DIR="${DATA_ROOT}/icons/hicolor/scalable/apps"
DESKTOP_DIR="${DATA_ROOT}/applications"

if ! command -v python3 >/dev/null 2>&1; then
  echo "Blad: wymagany jest python3." >&2
  exit 1
fi

if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
  echo "Blad: NIE uruchamiaj instalatora jako root (sudo)." >&2
  exit 1
fi

mkdir -p "$BIN_DIR" "$APP_DIR/ui" "$APP_DIR/assets" "$ICON_DIR" "$DESKTOP_DIR"

SCRIPT_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

fetch_file() {
  local rel="$1"
  local dst="$2"
  if [[ -n "$SCRIPT_DIR" && -f "${SCRIPT_DIR}/${rel}" ]]; then
    cp "${SCRIPT_DIR}/${rel}" "$dst"
  elif command -v curl >/dev/null 2>&1; then
    curl -fsSL "${RAW_BASE}/${rel}" -o "$dst"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dst" "${RAW_BASE}/${rel}"
  else
    echo "Blad: zainstaluj curl lub wget, aby pobrac ${rel}." >&2
    exit 1
  fi
}

fetch_file "kscheck" "${APP_DIR}/kscheck"
fetch_file "kscheck-gui" "${APP_DIR}/kscheck-gui"
fetch_file "ui/main.qml" "${APP_DIR}/ui/main.qml"
fetch_file "assets/kscheck.svg" "${APP_DIR}/assets/kscheck.svg"

chmod +x "${APP_DIR}/kscheck" "${APP_DIR}/kscheck-gui"
cp "${APP_DIR}/assets/kscheck.svg" "${ICON_DIR}/kscheck.svg"

ln -sf "${APP_DIR}/kscheck" "${BIN_DIR}/kscheck"
ln -sf "${APP_DIR}/kscheck-gui" "${BIN_DIR}/kscheck-gui"

cat > "${DESKTOP_DIR}/kscheck.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=kscheck
GenericName=Steam & Proton Repair
Comment=Diagnostyka, testy GPU, auto-konfiguracja i bezpieczna naprawa Steam / Proton
Exec=${BIN_DIR}/kscheck-gui
Icon=${ICON_DIR}/kscheck.svg
Terminal=false
Categories=System;Utility;Game;
Keywords=steam;proton;repair;vulkan;cachyos;kde;wayland;
EOF

echo "[OK] Zainstalowano kscheck v2.0.0 w ${APP_DIR}"
echo "[OK] Komendy: ${BIN_DIR}/kscheck (TUI/CLI) oraz ${BIN_DIR}/kscheck-gui (Qt6/QML)"
echo "[OK] Skrot w menu aplikacji KDE: ${DESKTOP_DIR}/kscheck.desktop"

if ! python3 -c "import PySide6.QtQml" >/dev/null 2>&1; then
  echo
  echo "[INFO] Aby uruchomic okienkowe GUI QML (kscheck-gui), zainstaluj PySide6:"
  if command -v pacman >/dev/null 2>&1; then
    echo "  sudo pacman -S pyside6"
  elif command -v dnf >/dev/null 2>&1; then
    echo "  sudo dnf install python3-pyside6"
  elif command -v apt-get >/dev/null 2>&1; then
    echo "  sudo apt install python3-pyside6.qtqml python3-pyside6.qtquick"
  else
    echo "  zainstaluj pakiet python3-pyside6 / pyside6 w swoim systemie"
  fi
fi

case ":${PATH}:" in
  *":${BIN_DIR}:"*)
    echo "[OK] Mozesz uruchomic: kscheck-gui  lub  kscheck"
    ;;
  *)
    if [[ "${SHELL:-}" == *fish* ]] || command -v fish >/dev/null 2>&1; then
      echo "[UWAGA] Dodaj ~/.local/bin do PATH (fish):"
      echo "  fish_add_path ~/.local/bin"
    fi
    echo "[UWAGA] Dla bash/zsh dodaj do ~/.bashrc lub ~/.zshrc:"
    echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
    ;;
esac
