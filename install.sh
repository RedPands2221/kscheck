#!/usr/bin/env bash
# Prosty instalator kscheck (CachyOS, Arch, SteamOS/Bazzite, Fedora, Debian/Ubuntu, KDE / Wayland)
set -euo pipefail

RAW_URL="https://raw.githubusercontent.com/RedPands2221/kscheck/main/kscheck"
BIN_DIR="${HOME}/.local/bin"
DEST="${BIN_DIR}/kscheck"

if ! command -v python3 >/dev/null 2>&1; then
  echo "Blad: wymagany jest python3 (biblioteka standardowa, bez pip)." >&2
  exit 1
fi

if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
  echo "Blad: NIE uruchamiaj instalatora jako root (sudo)." >&2
  exit 1
fi

mkdir -p "$BIN_DIR"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [[ -f "${SCRIPT_DIR}/kscheck" ]]; then
  cp "${SCRIPT_DIR}/kscheck" "$DEST"
else
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$RAW_URL" -o "$DEST"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$DEST" "$RAW_URL"
  else
    echo "Blad: zainstaluj curl lub wget, aby pobrac kscheck." >&2
    exit 1
  fi
fi

chmod +x "$DEST"
echo "[OK] Zainstalowano: ${DEST}"

case ":${PATH}:" in
  *":${BIN_DIR}:"*)
    echo "[OK] Mozesz uruchomic narzedzie wpisujac: kscheck"
    ;;
  *)
    echo "[UWAGA] Dodaj ponizsza linie do ~/.bashrc lub ~/.zshrc i otworz nowy terminal:"
    echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
    ;;
esac

echo
echo "Szybki start:"
echo "  kscheck                  # pelne UI konsolowe (TUI)"
echo "  kscheck --init-config    # auto-konfiguracja"
echo "  kscheck --auto           # szybki test + raport"
echo "  kscheck --fix --dry-run  # podglad bezpiecznej auto-naprawy"
