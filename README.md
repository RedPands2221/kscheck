# kscheck

Zaawansowane, jednoplikowe narzędzie konsolowe (**TUI + CLI**) do diagnostyki, auto-konfiguracji i bezpiecznej naprawy **Steam / Proton** na Linuksie.

Działa bez dodatkowych pakietów `pip` (wyłącznie standardowa biblioteka Python 3). Zaprojektowane z myślą o **CachyOS**, **Arch Linux**, **SteamOS / Bazzite**, **Fedora**, **Debian / Ubuntu**, **openSUSE** oraz środowiskach **KDE Plasma (Wayland / X11)**, GNOME, Hyprland i Sway.

> **Zakres bezpieczeństwa:** `kscheck` korzysta wyłącznie z oficjalnych mechanizmów Steam / Proton. Nie obchodzi DRM Steam, nie konfiguruje obejść (np. `Spacewar` / AppID `480`), nie uruchamia `sudo` automatycznie, nie modyfikuje `~/.bashrc` i nie usuwa danych gier (tworzy kopie zapasowe `.bak_<data>`).

---

## Najważniejsze funkcje

- **Pełnoekranowe UI konsolowe (TUI `curses`)** z 8 zakładkami, paskiem **Health Score (0–100)**, 4 motywami kolorów (`ocean`, `emerald`, `amber`, `mono`), wyszukiwaniem (`/`), sortowaniem (`s`), oknami szczegółów, podglądem logów i automatycznym fallbackiem do prostego menu (`--simple`).
- **Auto-konfiguracja (`~/.config/kscheck/config.json`)** — wykrywa tryb instalacji Steam (`native` / `flatpak` / `snap`), biblioteki z `libraryfolders.vdf`, wersje Proton (`Proton*`, `proton-cachyos`, `compatibilitytools.d`), `Steamworks Common Redistributables` (`228980`), dystrybucję, KDE/Wayland/XWayland, powiadomienia (`notify-send` / `kdialog`) i narzędzia gamingowe (`gamemoderun`, `mangohud`, `gamescope`, `vulkaninfo`).
- **Własny parser VDF/ACF** — bezpiecznie parsuje `libraryfolders.vdf` i `appmanifest_*.acf`, dekoduje `StateFlags` (w tym wstrzymane pobierania `512` / `1024`), wykrywa puste lub uszkodzone manifesty oraz niedokończone `steamapps/downloading/<ID>`.
- **Inteligentna analiza `steam_appid.txt`** — porównuje zawartość z właściwym AppID gry, więc nie podnosi fałszywego alarmu dla gier, które poprawnie mają własny AppID (np. CS2 = `730`).
- **Diagnostyka `Missing game executable` (`--check-exe`)** — wykrywa m.in. różnice wielkości liter na `ext4`/`btrfs`, pusty folder gry / `SizeOnDisk=0` (brak wymuszonego Protona), `StateFlags != 4`, przeniesienie do innej biblioteki oraz ścieżkę z innego `/home/<user>`.
- **Bezpieczna auto-naprawa (`--fix` / `--auto-fix`)**:
  - usuwa przez `rmdir` wyłącznie **całkowicie puste** pozostałości w `steamapps/downloading/` (przy `StateFlags=4` i zamkniętym Steam),
  - przenosi niepełne prefiksy `compatdata/<ID>` (z wyłączeniem chronionych AppID, domyślnie `480`) do kopii zapasowej `.bak_<data>`,
  - kolejkuje oficjalne weryfikacje `steam://validate/<ID>`,
  - z flagą `--clean-logs` archiwizuje logi `~/steam-*.log` (`PROTON_LOG=1`),
  - obsługuje `--dry-run` (symulacja bez zmian na dysku) i `-y` / `--yes`.
- **Wsparcie KDE Plasma / Wayland / CachyOS** — sprawdza `XDG_RUNTIME_DIR`, `XWayland`, `proton-cachyos` w `/usr/share/steam/compatibilitytools.d/`, fallback powiadomień `kdialog`, UTF-8 / ASCII box-drawing w Konsole/Kitty/Alacritty/Foot/TTY oraz podpowiada właściwe pakiety (`pacman` / `dnf` / `apt` / `zypper`).
- **Automatyzacja i harmonogram** — generuje jednostki `systemd --user` (`--install-timer`), eksportuje raporty `.txt` i `.json`, zwraca kody wyjścia `0` (`OK`), `1` (`UWAGA`), `2` (`BLAD`).

---

## Pobranie i instalacja

### Opcja 1: Jeden plik `kscheck` (zalecane)

```bash
mkdir -p ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/RedPands2221/kscheck/main/kscheck -o ~/.local/bin/kscheck
chmod +x ~/.local/bin/kscheck
```

### Opcja 2: Skrypt instalacyjny

```bash
curl -fsSL https://raw.githubusercontent.com/RedPands2221/kscheck/main/install.sh | bash
```

### Opcja 3: Z `git clone`

```bash
git clone https://github.com/RedPands2221/kscheck.git
cd kscheck
./install.sh
```

Jeśli `~/.local/bin` nie jest jeszcze w `PATH`, dodaj do `~/.bashrc` lub `~/.zshrc`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

---

## Użycie

```bash
kscheck                          # pełne UI konsolowe (TUI)
kscheck --simple                 # proste menu tekstowe (mały terminal / TTY)
kscheck --init-config            # auto-konfiguracja i zapis config.json
kscheck --auto                   # szybki check + raport + kod wyjścia 0/1/2
kscheck --auto --quiet --notify  # cichy check + powiadomienie (notify-send / kdialog)
kscheck --scan                   # pełny raport tekstowy
kscheck --json                   # pełny raport JSON
kscheck --fix --dry-run          # podgląd bezpiecznej auto-naprawy (bez zmian)
kscheck --fix                    # bezpieczna auto-naprawa z potwierdzeniem
kscheck --fix --clean-logs       # jw. + archiwizacja ~/steam-*.log
kscheck --check-exe "/sciezka/do/gry.exe"   # diagnostyka "Missing game executable"
kscheck --clean-cache            # kopia zapasowa i odświeżenie cache Steam
kscheck --reset-prefix <APPID>   # kopia zapasowa i reset compatdata/<APPID>
kscheck --validate <APPID>       # oficjalna weryfikacja steam://validate/<APPID>
kscheck --install-timer          # zapis jednostek systemd --user (co 6h)
kscheck --uninstall              # usunięcie ~/.local/bin/kscheck
```

### Skróty klawiszowe w TUI

| Klawisz | Akcja |
| --- | --- |
| `1`–`8` / `Tab` | Przełączanie zakładek |
| `↑` `↓` / `j` `k` / `PgUp` `PgDn` | Nawigacja i przewijanie |
| `Enter` | Szczegóły / wykonanie akcji |
| `/` | Filtrowanie listy gier |
| `S` | Zmiana sortowania (`status` / `name` / `appid` / `size`) |
| `R` | Ponowny pełny audyt |
| `F` | Auto-Naprawa (z potwierdzeniem) |
| `D` | Przełącz tryb symulacji (`DRY-RUN`) |
| `T` | Zmiana motywu (`ocean` / `emerald` / `amber` / `mono`) |
| `V` | Oficjalna weryfikacja zaznaczonej gry |
| `?` | Pomoc |
| `Q` | Wyjście |

---

## Wymagania

- Linux (x86_64 / arm64)
- `python3` (3.8+, tylko biblioteka standardowa)
- Opcjonalnie: `findmnt`, `libnotify` (`notify-send`) lub `kdialog` (KDE), `vulkan-tools` (`vulkaninfo`), `systemd` (`--install-timer`)

## Licencja

[MIT](LICENSE)
