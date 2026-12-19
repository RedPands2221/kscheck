#!/usr/bin/env bash
# Instalator kscheck v3.0.0 (Go Engine + Qt6/QML GUI dla KDE Plasma / Wayland / CachyOS)
set -euo pipefail

REPO="RedPands2221/kscheck"
REL_BASE="https://github.com/${REPO}/releases/latest/download"
BIN_DIR="${HOME}/.local/bin"
DATA_ROOT="${XDG_DATA_HOME:-${HOME}/.local/share}"
APP_DIR="${DATA_ROOT}/kscheck"
ICON_DIR="${DATA_ROOT}/icons/hicolor/scalable/apps"
DESKTOP_DIR="${DATA_ROOT}/applications"

if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
  echo "Blad: NIE uruchamiaj instalatora jako root (sudo)." >&2
  exit 1
fi

ARCH_RAW="$(uname -m)"
case "$ARCH_RAW" in
  x86_64|amd64) GO_ARCH="amd64" ;;
  aarch64|arm64) GO_ARCH="arm64" ;;
  *)
    echo "Blad: nieobslugiwana architektura CPU: ${ARCH_RAW}" >&2
    exit 1
    ;;
esac

ASSET_BIN="kscheck-linux-${GO_ARCH}"
ASSET_UI="kscheck-ui.tar.gz"

mkdir -p "$BIN_DIR" "$APP_DIR" "$ICON_DIR" "$DESKTOP_DIR"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

SCRIPT_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

download() {
  local url="$1" dst="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$dst"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dst" "$url"
  else
    echo "Blad: zainstaluj curl lub wget." >&2
    exit 1
  fi
}

verify_sha256() {
  local file="$1" expected_name="$2" sums_file="$3"
  local expected actual
  expected="$(awk -v f="$expected_name" '$2==f || $2=="*"f {print tolower($1); exit}' "$sums_file")"
  if [[ -z "$expected" ]]; then
    echo "Blad: brak sumy SHA-256 dla ${expected_name} w SHA256SUMS." >&2
    exit 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$file" | awk '{print tolower($1)}')"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$file" | awk '{print tolower($1)}')"
  else
    echo "[UWAGA] Brak sha256sum — pominieto weryfikacje sumy kontrolnej."
    return 0
  fi
  if [[ "$actual" != "$expected" ]]; then
    echo "Blad: niezgodna suma SHA-256 dla ${expected_name}!" >&2
    exit 1
  fi
  echo "[OK] SHA-256 zweryfikowane: ${expected_name}"
}

if [[ -n "$SCRIPT_DIR" && -f "${SCRIPT_DIR}/dist/${ASSET_BIN}" && -f "${SCRIPT_DIR}/kscheck-gui" ]]; then
  cp "${SCRIPT_DIR}/dist/${ASSET_BIN}" "${BIN_DIR}/kscheck"
  mkdir -p "${APP_DIR}/ui" "${APP_DIR}/assets/icons"
  cp "${SCRIPT_DIR}/kscheck-gui" "${APP_DIR}/kscheck-gui"
  cp "${SCRIPT_DIR}/ui/main.qml" "${APP_DIR}/ui/main.qml"
  cp "${SCRIPT_DIR}/assets/kscheck.svg" "${APP_DIR}/assets/kscheck.svg"
  cp "${SCRIPT_DIR}/assets/icons/"*.svg "${APP_DIR}/assets/icons/"
elif [[ -n "$SCRIPT_DIR" && -f "${SCRIPT_DIR}/go.mod" ]] && command -v go >/dev/null 2>&1; then
  echo "[INFO] Kompiluje kscheck (Go) lokalnie..."
  (cd "$SCRIPT_DIR" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "${BIN_DIR}/kscheck" ./cmd/kscheck)
  mkdir -p "${APP_DIR}/ui" "${APP_DIR}/assets/icons"
  cp "${SCRIPT_DIR}/kscheck-gui" "${APP_DIR}/kscheck-gui"
  cp "${SCRIPT_DIR}/ui/main.qml" "${APP_DIR}/ui/main.qml"
  cp "${SCRIPT_DIR}/assets/kscheck.svg" "${APP_DIR}/assets/kscheck.svg"
  cp "${SCRIPT_DIR}/assets/icons/"*.svg "${APP_DIR}/assets/icons/"
else
  echo "[INFO] Pobieram najnowsze wydanie kscheck z GitHub Releases (${GO_ARCH})..."
  download "${REL_BASE}/SHA256SUMS" "${TMP_DIR}/SHA256SUMS"
  download "${REL_BASE}/${ASSET_BIN}" "${TMP_DIR}/${ASSET_BIN}"
  download "${REL_BASE}/${ASSET_UI}" "${TMP_DIR}/${ASSET_UI}"
  verify_sha256 "${TMP_DIR}/${ASSET_BIN}" "$ASSET_BIN" "${TMP_DIR}/SHA256SUMS"
  verify_sha256 "${TMP_DIR}/${ASSET_UI}" "$ASSET_UI" "${TMP_DIR}/SHA256SUMS"
  cp "${TMP_DIR}/${ASSET_BIN}" "${BIN_DIR}/kscheck"
  tar -xzf "${TMP_DIR}/${ASSET_UI}" -C "$APP_DIR"
fi

chmod +x "${BIN_DIR}/kscheck" "${APP_DIR}/kscheck-gui"
ln -sf "${APP_DIR}/kscheck-gui" "${BIN_DIR}/kscheck-gui"
cp "${APP_DIR}/assets/kscheck.svg" "${ICON_DIR}/kscheck.svg"

cat > "${DESKTOP_DIR}/kscheck.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=kscheck
GenericName=Steam & Proton Repair
Comment=Szybka diagnostyka (Go), testy GPU/Linux Core, auto-aktualizacja i bezpieczna naprawa Steam / Proton
Exec=${BIN_DIR}/kscheck-gui
Icon=${ICON_DIR}/kscheck.svg
Terminal=false
Categories=System;Utility;Game;
Keywords=steam;proton;repair;vulkan;cachyos;kde;wayland;go;
EOF

echo "[OK] Zainstalowano: ${BIN_DIR}/kscheck (Go) oraz ${BIN_DIR}/kscheck-gui (Qt6/QML)"
echo "[OK] Skrot w menu aplikacji KDE: ${DESKTOP_DIR}/kscheck.desktop"

if ! command -v python3 >/dev/null 2>&1 || ! python3 -c "import PySide6.QtQml" >/dev/null 2>&1; then
  echo
  echo "[INFO] Aby uruchomic okienkowe GUI (kscheck-gui), zainstaluj PySide6:"
  if command -v pacman >/dev/null 2>&1; then
    echo "  sudo pacman -S pyside6"
  elif command -v dnf >/dev/null 2>&1; then
    echo "  sudo dnf install python3-pyside6"
  elif command -v apt-get >/dev/null 2>&1; then
    echo "  sudo apt install python3-pyside6.qtqml python3-pyside6.qtquick"
  fi
fi

case ":${PATH}:" in
  *":${BIN_DIR}:"*)
    echo "[OK] Uruchom: kscheck-gui  lub  kscheck"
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
