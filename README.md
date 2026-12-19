# kscheck v3.0.0

Przebudowany od zera silnik w **Go** (`CGO_ENABLED=0`, skanowanie i testy równoległe na goroutines) + zupełnie nowy, dopracowany interfejs **Qt6 / QML (`kscheck-gui`)** dla **CachyOS**, **Arch Linux**, **KDE Plasma (Wayland / X11)**, **Hyprland**, **GNOME**, **SteamOS / Bazzite**, **Fedora**, **Debian / Ubuntu**.

> **Bezpieczeństwo:** aplikacja nigdy nie uruchamia się jako `root`. Dostęp do **Linux Core** (`sysctl`, `limits.d`, `chown` wyłącznie na katalogach Steam, grupy `video`/`render`, `fstrim.timer`, pakiety Vulkan/`GameMode`/`MangoHud`) działa przez natywne okno hasła **Polkit (`pkexec`)** w GUI (lub `sudo` w CLI) z podglądem dokładnej komendy. Nie obchodzi DRM Steam i pomija `AppID 480` (`Spacewar`).

---

## Co nowego w v3.0.0

- **Szybki silnik Go (`kscheck`)** — zero zależności runtime, równoległe skanowanie bibliotek/gier/prefiksów i testów GPU/sieci w milisekundach (`amd64` + `arm64`).
- **Auto-Aktualizacja z weryfikacją SHA-256 (`kscheck --update`)** — pobiera nowe wydania z GitHub Releases, weryfikuje `SHA256SUMS`, atomowo podmienia binarkę (kopia `.prev`) i pakiet UI Qt6/QML.
- **Zupełnie nowy wygląd Qt6 / QML (`kscheck-gui`)**:
  - 6 dopracowanych motywów: **Midnight**, **CachyOS Aurora**, **KDE Dark**, **Emerald**, **Amber**, **Daylight**,
  - subtelne tło ambient, animowany pierścień **Health Score (0–100)**, paski wykorzystania dysku/RAM i czasu skanu (`⚡ ms`),
  - baner dostępnej aktualizacji w jednym kliknięciu,
  - **8 zakładek**: *Przegląd*, *Gry i manifesty*, *Auto-Naprawa*, *Linux Core*, *Testy na żywo*, *Brak `.exe`*, *Aktualizacje i Opcje*, *Logi i pomoc*.
- **Nowy panel `Linux Core`** — CPU / governor / CachyOS `sched_ext`, RAM / Swap / ZRAM / `swappiness`, GPU & sterownik, `vm.max_map_count`, `split_lock_mitigate`, `inotify.max_user_watches`, `nofile`, `fstrim.timer`, aktywny agent Polkit, archiwizacja osieroconych `compatdata/` oraz podgląd błędów jądra (`journalctl -k -b`).
- **Lepsze checki i testy na żywo** — równoległe testy **Vulkan**, **OpenGL**, **zapisu bibliotek**, **`/dev/dri`**, **Wayland / XWayland / PipeWire / Polkit**, **limitów jądra**, **serwerów Steam HTTPS** oraz **zegara systemowego / TLS**.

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
kscheck-gui                         # nowoczesna aplikacja Qt6/QML (lub z menu KDE)
kscheck                             # szybki skan + podsumowanie
kscheck --scan                      # pełny raport tekstowy
kscheck --json                      # pełny raport JSON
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
