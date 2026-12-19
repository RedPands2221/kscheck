# kscheck v3.2.0

Przebudowany od zera silnik w **Go** (`CGO_ENABLED=0`, skanowanie i testy równoległe na goroutines) + dopracowany interfejs **Qt6 / QML (`kscheck-gui`)** dla **CachyOS**, **Arch Linux**, **KDE Plasma (Wayland / X11)**, **Hyprland**, **GNOME**, **SteamOS / Bazzite**, **Fedora**, **Debian / Ubuntu**.

> **Bezpieczeństwo:** aplikacja nigdy nie uruchamia się jako `root`. Dostęp do **Linux Core** (`sysctl`, `limits.d`, `userns_clone`, `chown` wyłącznie na katalogach Steam, grupy `video`/`render`, `fstrim.timer`, pakiety Vulkan/`GameMode`/`MangoHud`) działa przez natywne okno hasła **Polkit (`pkexec`)** w GUI (lub `sudo` w CLI) z podglądem dokładnej komendy. Nie obchodzi DRM Steam i pomija `AppID 480` (`Spacewar`).

---

## Co nowego w v3.2.0

- **Analizator błędów i kodów (`internal/errdb`)** — zamiast sztucznego pompowania pustej listy wpisów, łączy:
  - kuratorowane reguły diagnostyczne (Steam / `Application load error V:0000065432`, `Missing game executable`, Proton/Wine/`bwrap`/`esync`, GPU/Vulkan/DXVK/VKD3D/AMDGPU/NVIDIA Xid/Intel, DLL/`.so`, `.NET`/`Mono`/Media Foundation, EAC/BattlEye, Unreal/Unity/Java, Wayland/Audio/TLS),
  - **9 rodzin dekoderów dynamicznych**, które matematycznie pokrywają całą 32-bitową przestrzeń kodów **`HRESULT` / `DXGI` / `Direct3D` / `NTSTATUS`** (`0x80000000–0xFFFFFFFF`), **`VkResult`**, **`Steam EResult` (1–127)**, **sygnały POSIX (129–159)**, **`errno` Linuxa**, **kody HTTP (4xx/5xx)** oraz dynamiczne brakujące **`.dll` / `.so`**.
- **Automatyczny skaner logów Steam/Proton** — równolegle i bezpiecznie analizuje tylko dozwolone pliki logów (`content_log.txt`, `compat_log.txt`, `console_log.txt`, `shader_log.txt`, `gameprocess_log.txt`, `bootstrap_log.txt`, `stderr.txt` + `~/steam-*.log`), bez dotykania plików kont/tokenów, z automatycznym ukrywaniem wrażliwych linii.
- **Nowe bezpieczne akcje naprawcze:**
  - `Napraw Runtime + Redist` (`steam://validate/` dla `228980`, `1070560`, `1391110`, `1628350` i zainstalowanych nowszych `Steam Linux Runtime`, np. `4183110`),
  - `Odśwież shadercache` (kopia `.bak_<data>`, wymaga zamkniętego Steam),
  - `Zakończ wiszące procesy Wine/Proton` (uprzejmy `SIGTERM` wyłącznie dla procesów `wineserver`, `steam-runtime-supervisor` i `proton` bieżącego użytkownika),
  - `Linux Core`: odczyt `unprivileged_userns_clone` (naprawa `bwrap` / `pressure-vessel` przez Polkit) oraz trybu `THP`.
- **Obejścia kompatybilności GPU / CPU / Wayland (`--profiles` + zakładka `Diagnoza błędów`)** — wykrywa producenta/sterownik/VRAM GPU, multi-GPU (Optimus / `DRI_PRIME`), instrukcje CPU (`SSE4.2` / `AVX` / `AVX2` / `AVX-512`), liczbę wątków i sesję Wayland; pozwala połączyć bezpieczne flagi (`PROTON_USE_WINED3D=1`, `-dx11`, `VKD3D_CONFIG=no_upload_hvv`, `VKD3D_FEATURE_LEVEL=12_0`, `PROTON_ENABLE_NVAPI=1`, `VKD3D_CONFIG=dxr,dxr11`, `WINE_CPU_TOPOLOGY=4`, `PROTON_NO_ESYNC=1`, `PROTON_USE_NTSYNC=1`, `PROTON_ENABLE_WAYLAND=1`, `gamescope -F fsr`, `DXVK_FRAME_RATE=60`, `PROTON_LOG=1`) w jedną linię `%command%` i skopiować ją jednym kliknięciem.
- **Odświeżona zakładka `Diagnoza błędów`** — 3 podzakładki: *Analizator błędów*, *Brak `.exe`*, *Obejścia GPU / CPU*.

---

## Wcześniejsze wydania (v3.0–v3.1)

- **Szybki silnik Go (`kscheck`)** — zero zależności runtime, równoległe skanowanie bibliotek/gier/prefiksów i testów GPU/sieci w milisekundach (`amd64` + `arm64`).
- **Auto-Aktualizacja z weryfikacją SHA-256 (`kscheck --update`)** — pobiera nowe wydania z GitHub Releases, weryfikuje `SHA256SUMS`, atomowo podmienia binarkę (kopia `.prev`) i pakiet UI Qt6/QML.
- **Interfejs Qt6 / QML (`kscheck-gui`)** — wektorowe logo + 22 ikony SVG, 6 motywów (**CachyOS**, **Midnight**, **KDE Dark**, **Emerald**, **Amber**, **Daylight**), animowany pierścień **Health Score (0–100)** oraz **8 zakładek**.

---

## Pobranie i instalacja

```bash
curl -fsSL https://raw.githubusercontent.com/RedPands2221/kscheck/main/install.sh | bash
```

Dla powłoki **`fish`** (CachyOS):

```fish
fish_add_path ~/.local/bin
kscheck-gui
```

## Najważniejsze polecenia CLI (Go)

```bash
kscheck-gui                         # aplikacja Qt6/QML (lub z menu KDE)
kscheck                             # szybki skan + podsumowanie
kscheck --scan                      # pełny raport tekstowy
kscheck --json                      # pełny raport JSON
kscheck --diagnose "0x887A0005"     # analiza dowolnego kodu / komunikatu / fragmentu logu
kscheck --scan-logs                 # skan dozwolonych logów Steam i ~/steam-*.log
kscheck --errdb-stats               # statystyki reguł i dekoderów dynamicznych
kscheck --profiles                  # obejścia GPU / CPU / Wayland pod Twój sprzęt (%command%)
kscheck --repair-runtimes --dry-run # podgląd weryfikacji Steam Linux Runtime + Redist 228980
kscheck --clean-shaders --dry-run   # podgląd archiwizacji shadercache (.bak)
kscheck --stop-hung --dry-run       # podgląd wiszących procesów Wine / Proton
kscheck --core                      # diagnostyka Linux Core
kscheck --tests                     # równoległe testy GPU / zapisu / Wayland / Steam
kscheck --kernel-logs               # ostatnie błędy jądra / GPU (journalctl -k -b)
kscheck --fix --dry-run             # podgląd bezpiecznej auto-naprawy
kscheck --fix                       # wykonanie bezpiecznej auto-naprawy
kscheck --sudo-fix                  # zalecane naprawy Linux Core przez pkexec / sudo
kscheck --check-exe "/sciezka.exe"  # diagnostyka Missing game executable
kscheck --archive-orphans           # archiwizacja osieroconych compatdata (.bak)
kscheck --check-update              # sprawdzenie nowej wersji na GitHub
kscheck --update                    # auto-aktualizacja z weryfikacją SHA-256
kscheck --init-config               # auto-konfiguracja ~/.config/kscheck/config.json
kscheck --install-timer             # timer systemd --user
```

## Licencja

[MIT](LICENSE)
