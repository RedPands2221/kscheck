# kscheck v2.0.0

Zaawansowane narzędzie (**Qt6/QML GUI + `curses` TUI + CLI**) do pełnej diagnostyki, aktywnych testów GPU/Steam, auto-konfiguracji i bezpiecznej naprawy **Steam / Proton** na Linuksie.

Zaprojektowane dla **CachyOS**, **Arch Linux**, **SteamOS / Bazzite**, **Fedora**, **Debian / Ubuntu**, **openSUSE** oraz środowisk **KDE Plasma (Wayland / X11)**, GNOME, Hyprland i Sway.

> **Bezpieczeństwo:** `kscheck` i `kscheck-gui` nigdy nie uruchamiają się jako `root`. Naprawy systemowe (`vm.max_map_count`, `nofile`, `chown` katalogów Steam, grupy `video`/`render`, pakiety Vulkan) działają **wyłącznie na żądanie użytkownika przez `pkexec` (graficzne okno hasła Polkit na KDE/Wayland) lub `sudo` w CLI**. Aplikacja nie obchodzi DRM Steam i pomija `AppID 480` (`Spacewar`) w auto-naprawie.

---

## Co zawiera v2.0.0

### 1. Aplikacja okienkowa Qt6 / QML (`kscheck-gui`)
- **Przegląd (Dashboard)** — animowany wskaźnik **Health Score (0–100)**, karty KPI, **Napraw wszystko (1 klik)**, **Skanuj ponownie**, **Uruchom testy**, przełącznik **DRY-RUN**, lista problemów z przyciskiem `Zweryfikuj` oraz paski dysków bibliotek.
- **Gry i manifesty** — wyszukiwarka, filtry (`Wszystkie`, `Błędy`, `Uwagi`, `OK`, `Protony`), wysuwany panel szczegółów z przyciskami `Zweryfikuj w Steam`, `Reset prefiksu Proton (.bak)` oraz `Otwórz folder gry`.
- **Auto-Naprawa + `pkexec` / Polkit** — dwie sekcje:
  - *Bezpieczne naprawy użytkownika (bez hasła)*: puste `steamapps/downloading/`, niepełne `compatdata/` (`.bak_<data>`, bez `480`), kolejka `steam://validate/<ID>`, odświeżanie cache Steam, archiwizacja `~/steam-*.log`.
  - *Naprawy systemowe (prosi o hasło przez `pkexec`)*: `vm.max_map_count=2147483642`, limit `nofile` (`esync`), grupy `video`/`render`, `chown` wyłącznie na wykrytych katalogach Steam oraz instalacja pakietów Vulkan / `GameMode` / `MangoHud`. Każda akcja pokazuje podgląd dokładnej komendy i prosi o potwierdzenie.
- **Aktywne testy na żywo (`Testy na żywo`)** — uruchamia prawdziwe testy: **Vulkan** (`vulkaninfo --summary`), **OpenGL** (`glxinfo -B`), **zapisu w bibliotekach Steam**, **`/dev/dri/renderD*`**, **KDE/Wayland/XWayland/Audio (PipeWire/Pulse)**, **limitów jądra** oraz **łączności HTTPS z serwerami Steam**.
- **Diagnostyka `Missing game executable` (`Brak .exe`)** — wykrywa różnice wielkości liter na `ext4`/`btrfs`, pusty katalog / `SizeOnDisk=0`, wstrzymane `StateFlags` (`566` / `1554` / `1026`), przeniesienie do innej biblioteki oraz ścieżkę innego użytkownika.
- **Auto-Konfiguracja i integracja z KDE** — wykrywa Steam/Protony/`proton-cachyos`, zapisuje `~/.config/kscheck/config.json`, 5 motywów (`slate`, `cachy`, `emerald`, `amber`, `light`), skrót w menu aplikacji KDE (`kscheck.desktop`) i timer `systemd --user`.
- **Logi i encyklopedia** — podgląd `last_report.txt` i `~/steam-*.log`, eksport raportu, archiwizacja logów oraz polska encyklopedia błędów (w tym `V/3/5/P:0000065432`, `Missing game executable`, KDE/Wayland, CachyOS).

### 2. Narzędzie konsolowe (`kscheck` — `curses` TUI + CLI)
- Pełny interfejs konsolowy bez zależności (`python3` stdlib), kompatybilny z Konsole, Kitty, Alacritty, Foot i TTY.

---

## Pobranie i instalacja

### Pełny pakiet (GUI Qt6/QML + CLI/TUI + skrót w menu KDE)

```bash
curl -fsSL https://raw.githubusercontent.com/RedPands2221/kscheck/main/install.sh | bash
```

Jeśli używasz powłoki **`fish`** (domyślnej w CachyOS) i `~/.local/bin` nie jest w `PATH`:

```fish
fish_add_path ~/.local/bin
```

Dla `bash` / `zsh`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

### Sam plik konsolowy (CLI/TUI bez GUI)

```bash
mkdir -p ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/RedPands2221/kscheck/main/kscheck -o ~/.local/bin/kscheck
chmod +x ~/.local/bin/kscheck
```

### Z `git clone`

```bash
git clone https://github.com/RedPands2221/kscheck.git && cd kscheck && ./install.sh
```

---

## Użycie

```bash
kscheck-gui                        # nowoczesna aplikacja Qt6/QML (lub z menu KDE: kscheck)
kscheck-gui --dry-run              # aplikacja GUI w trybie symulacji (bez zmian)
kscheck --gui                      # uruchamia kscheck-gui
kscheck                            # pełnoekranowe TUI konsolowe (curses)
kscheck --tests                    # aktywne testy Vulkan / OpenGL / zapisu / Wayland / Steam
kscheck --sudo-fix                 # zalecane naprawy systemowe (pkexec / sudo)
kscheck --fix --dry-run            # podgląd bezpiecznej auto-naprawy
kscheck --fix                      # bezpieczna auto-naprawa z potwierdzeniem
kscheck --auto --quiet --notify    # cichy check + powiadomienie (notify-send / kdialog)
kscheck --check-exe "/sciezka.exe" # diagnostyka "Missing game executable"
kscheck --json                     # pełny raport JSON
kscheck --init-config              # auto-konfiguracja ~/.config/kscheck/config.json
```

## Wymagania

- `python3` (3.8+, biblioteka standardowa dla `kscheck` CLI/TUI)
- Dla `kscheck-gui`: **`PySide6`** (Qt6/QML — na CachyOS/Arch: `sudo pacman -S pyside6`, na CachyOS często już zainstalowane)
- Opcjonalnie: `polkit` (`pkexec`), `vulkan-tools` (`vulkaninfo`), `mesa-utils`/`mesa-demos` (`glxinfo`), `libnotify` (`notify-send`) lub `kdialog` (KDE)

## Licencja

[MIT](LICENSE)
