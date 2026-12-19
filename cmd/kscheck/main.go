package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/RedPands2221/kscheck/internal/audit"
	"github.com/RedPands2221/kscheck/internal/config"
	"github.com/RedPands2221/kscheck/internal/env"
	"github.com/RedPands2221/kscheck/internal/errdb"
	"github.com/RedPands2221/kscheck/internal/repair"
	"github.com/RedPands2221/kscheck/internal/tests"
	"github.com/RedPands2221/kscheck/internal/types"
	"github.com/RedPands2221/kscheck/internal/updater"
)

var encyclopedia = []types.EncyclopediaItem{
	{
		Title:   "Application load error V / 3 / 5 / P:0000065432",
		Summary: "Blad komunikacji mechanizmu SteamStub/DRM gry z klientem Steam.",
		Body: []string{
			"Przyczyny: niezgodny steam_appid.txt, uszkodzone/zmodyfikowane pliki gry, partycja NTFS/exFAT lub noexec, uszkodzony prefiks Proton, konflikt z innym procesem.",
			"Naprawa: zamknij inne gry -> oficjalna weryfikacja (steam://validate/<ID>) -> przenies biblioteke na ext4/btrfs -> zresetuj compatdata/<ID> -> przetestuj inna wersje Protona.",
			"Uwaga: kscheck korzysta wylacznie z oficjalnych mechanizmow Steam/Proton (pomija AppID 480 / Spacewar).",
		},
	},
	{
		Title:   "Missing game executable (np. SniperElite4.exe)",
		Summary: "Steam nie znajduje pliku wykonywalnego gry pod oczekiwana sciezka.",
		Body: []string{
			"Przyczyny: brak wymuszonego Protona dla gry Windows (pusty folder / SizeOnDisk=0), wstrzymana aktualizacja (StateFlags 566 / 1554 / 1026), roznica wielkosci liter na ext4/btrfs, przeniesiony folder lub odmontowany dysk.",
			"Naprawa: uzyj zakladki 'Brak .exe' lub flagi --check-exe \"<sciezka>\" -> wlacz Proton w Wlasciwosci -> Zgodnosc -> zweryfikuj spojnosc plikow.",
		},
	},
	{
		Title:   "KDE Plasma / Wayland / Hyprland",
		Summary: "Wskazowki dla nowoczesnych sesji Wayland i XWayland.",
		Body: []string{
			"XDG_RUNTIME_DIR i XWayland musza byc aktywne dla wiekszosci gier Proton/Wine.",
			"Opcjonalny sterownik natywny Wayland w nowszym Protonie (CachyOS / GE): PROTON_ENABLE_WAYLAND=1 %command%.",
			"Dla gier natywnych SDL z problemem skalowania: SDL_VIDEODRIVER=wayland lub x11.",
			"Skalowanie interfejsu Steam na HiDPI: STEAM_FORCE_DESKTOPUI_SCALING=1.25.",
		},
	},
	{
		Title:   "CachyOS / Linux Core / sched-ext",
		Summary: "Optymalizacja jadra i narzedzi na CachyOS oraz Arch Linux.",
		Body: []string{
			"Wymagane 64- i 32-bitowe sterowniki Vulkan: vulkan-icd-loader, lib32-vulkan-icd-loader, vulkan-tools.",
			"kscheck wykrywa proton-cachyos, sched-ext (scx), ZRAM, vm.max_map_count oraz split_lock_mitigate.",
			"W zakladce 'Auto-Naprawa' mozesz bezpiecznie zastosowac tuning jadra przez graficzne okno hasla Polkit (pkexec).",
		},
	},
	{
		Title:   "Disk Write Error / Content File Locked",
		Summary: "Bledy zapisu i zablokowanych plikow przy aktualizacjach Steam.",
		Body: []string{
			"Sprawdz wolne miejsce (>= 10 GB), flagi montowania (brak ro / noexec) oraz wlasciciela plikow (brak root-owned plikow po przypadkowym sudo).",
			"Przy Content File Locked zamknij gre i calkowicie zamknij Steam (Steam -> Zakoncz).",
		},
	},
	{
		Title:   "Czarny ekran / crash DX12 / Vulkan / shadery",
		Summary: "Problemy graficzne, kompilacji shaderow i limitow pamieci.",
		Body: []string{
			"Ustaw vm.max_map_count=2147483642, sprawdz uprawnienia /dev/dri/renderD* oraz odswiez shadercache przy zamknietym Steam.",
			"Do diagnostyki ustaw w Steam: PROTON_LOG=1 %command% i sprawdz ~/steam-<APPID>.log w zakladce 'Logi i pomoc'.",
		},
	},
	{
		Title:   "Brakujace MSVC++ / DirectX / .NET / PhysX",
		Summary: "Brakujace srodowiska uruchomieniowe Windows wewnatrz prefiksu Proton.",
		Body: []string{
			"Zweryfikuj Steamworks Common Redistributables (AppID 228980): steam://validate/228980.",
			"Jesli problem nie ustepuje, zresetuj prefiks compatdata/<ID> (bezpieczna kopia .bak_<data>).",
		},
	},
	{
		Title:   "Biale okno Steam / zawieszenia esync",
		Summary: "Uszkodzony cache przegladarki Steam lub za niski limit nofile.",
		Body: []string{
			"Zamknij Steam i odswiez cache (htmlcache / httpcache / appinfo.vdf) — przenoszone do .bak_<data>.",
			"Podnies limit nofile do >= 524288 (przez panel Linux Core / Auto-Naprawa).",
		},
	},
}

func formatBytes(n uint64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	v := float64(n)
	for i, u := range units {
		if v < 1024 || i == len(units)-1 {
			if i < 2 {
				return fmt.Sprintf("%d %s", int64(v), u)
			}
			return fmt.Sprintf("%.1f %s", v, u)
		}
		v /= 1024
	}
	return fmt.Sprintf("%d B", n)
}

func healthBar(score, width int) string {
	filled := int(float64(score)/100.0*float64(width) + 0.5)
	if filled < 0 {
		filled = 0
	} else if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func useColor(noColor bool) bool {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

func colorize(on bool, code, text string) string {
	if !on {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func formatReportText(rep types.AuditReport) string {
	var b strings.Builder
	sep := strings.Repeat("=", 74)
	sub := strings.Repeat("-", 74)
	fmt.Fprintf(&b, "%s\nkscheck v%s (Go) — Raport Steam / Proton / Linux Core\nData: %s | Czas skanu: %d ms | Health Score: %d/100 [%s]\n%s\n",
		sep, rep.Version, rep.Timestamp, rep.ScanDurationMs, rep.HealthScore, rep.Status, sep)
	e := rep.Env
	c := e.Core
	fmt.Fprintf(&b, "%s\n1. System, Pulpit i Linux Core\n%s\n", sub, sub)
	fmt.Fprintf(&b, "  Dystrybucja: %s | Kernel: %s (%s) | Uptime: %s\n", e.DistroName, e.Kernel, e.Arch, c.UptimeHuman)
	fmt.Fprintf(&b, "  Pulpit: %s (%s) | XWayland: %v | Audio: %s | Polkit: %s\n", e.Desktop, e.SessionType, e.XWaylandPresent, e.AudioServer, c.PolkitAgent)
	fmt.Fprintf(&b, "  CPU: %s (%d watkow, gov: %s) | sched_ext: %s %s\n", c.CPUModel, c.CPUThreads, c.CPUGovernor, c.SchedExtState, c.SchedExtOps)
	fmt.Fprintf(&b, "  RAM: %.1f%% (%s wolne / %s) | Swap: %s (ZRAM: %v)\n", c.MemUsedPct, formatBytes(c.MemAvailBytes), formatBytes(c.MemTotalBytes), formatBytes(c.SwapTotalBytes), c.ZramActive)
	fmt.Fprintf(&b, "  Steam: %s (%s) | uruchomiony: %v | Redist 228980: %v\n", rep.SteamMode, rep.SteamRoot, rep.SteamRunning, rep.SteamworksRedistInstalled)
	fmt.Fprintf(&b, "%s\n2. Biblioteki (%d)\n%s\n", sub, len(rep.Libraries), sub)
	for _, l := range rep.Libraries {
		fmt.Fprintf(&b, "  [%s] %s | %s | wolne: %s (%.0f%%)\n", l.Status, l.Path, l.FSType, formatBytes(l.FreeBytes), 100-l.UsedPct)
		for _, n := range l.Notes {
			fmt.Fprintf(&b, "         ! %s\n", n)
		}
	}
	fmt.Fprintf(&b, "%s\n3. Gry (%d)\n%s\n", sub, len(rep.Games), sub)
	for _, g := range rep.Games {
		fmt.Fprintf(&b, "  [%s] %s (%s) | %s | %s\n", g.Status, g.Name, g.AppID, g.StateDesc, formatBytes(g.SizeOnDisk))
		for _, gi := range g.Issues {
			fmt.Fprintf(&b, "         %s\n", gi)
		}
	}
	fmt.Fprintf(&b, "%s\nPODSUMOWANIE: OK=%d | UWAGA=%d | BLAD=%d | SCORE=%d/100 | SYGNATURY W LOGACH=%d\n%s\n",
		sep, rep.CntOK, rep.CntWarn, rep.CntFail, rep.HealthScore, len(rep.LogMatches), sep)
	if len(rep.LogMatches) > 0 {
		fmt.Fprintf(&b, "%s\n4. Sygnatury bledow z logow Steam/Proton (%d)\n%s\n", sub, len(rep.LogMatches), sub)
		for i, m := range rep.LogMatches {
			if i >= 20 {
				break
			}
			fmt.Fprintf(&b, "  [%s] %s (%s, x%d, %s)\n", m.Severity, m.Title, m.Category, m.Count, m.Source)
		}
	}
	return b.String()
}

func saveReportFiles(rep types.AuditReport, customTxt string, dryRun bool) (string, string) {
	sd := config.StateDir()
	txtP := customTxt
	if txtP == "" {
		txtP = filepath.Join(sd, "last_report.txt")
	}
	jsonP := filepath.Join(sd, "last_report.json")
	if dryRun {
		return txtP, jsonP
	}
	_ = os.MkdirAll(filepath.Dir(txtP), 0o755)
	_ = os.WriteFile(txtP, []byte(formatReportText(rep)), 0o644)
	_ = os.MkdirAll(sd, 0o755)
	if data, err := json.MarshalIndent(rep, "", "  "); err == nil {
		_ = os.WriteFile(jsonP, append(data, '\n'), 0o644)
	}
	return txtP, jsonP
}

func printSummary(rep types.AuditReport, clr bool, txtPath string, quiet bool) {
	rc := 0
	if rep.CntFail > 0 {
		rc = 2
	} else if rep.CntWarn > 0 {
		rc = 1
	}
	if quiet && rc == 0 {
		return
	}
	badge := colorize(clr, "32;1", "[OK]")
	if rep.Status == "UWAGA" {
		badge = colorize(clr, "33;1", "[UWAGA]")
	} else if rep.Status == "BLAD" {
		badge = colorize(clr, "31;1", "[BLAD]")
	}
	fmt.Println(strings.Repeat("=", 74))
	fmt.Printf("%s %s %s %d/100  |  OK: %d | UWAGA: %d | BLAD: %d  |  %d ms\n",
		colorize(clr, "1", "kscheck v"+rep.Version), badge, healthBar(rep.HealthScore, 12),
		rep.HealthScore, rep.CntOK, rep.CntWarn, rep.CntFail, rep.ScanDurationMs)
	fmt.Printf("System: %s | Pulpit: %s (%s) | Steam: %s\n", rep.Env.DistroName, rep.Env.Desktop, rep.Env.SessionType, rep.SteamMode)
	fmt.Println(strings.Repeat("=", 74))

	shown := 0
	for _, i := range rep.Issues {
		if i.Severity != "UWAGA" && i.Severity != "BLAD" {
			continue
		}
		if shown == 0 {
			fmt.Println(colorize(clr, "1", "  Wykryte problemy:"))
		}
		tag := colorize(clr, "33;1", "[UWAGA]")
		if i.Severity == "BLAD" {
			tag = colorize(clr, "31;1", "[BLAD]")
		}
		fmt.Printf("    * %s %s\n", tag, i.Message)
		shown++
		if shown >= 20 {
			break
		}
	}
	if shown == 0 {
		fmt.Println(colorize(clr, "32;1", "  Wszystkie sprawdzone elementy Steam / Proton / Linux Core wygladaja zdrowo."))
	}
	if txtPath != "" {
		fmt.Printf("\n  Raport: %s\n", txtPath)
	}
	if rc > 0 {
		fmt.Println("  GUI: kscheck-gui   |   Diagnoza: kscheck --diagnose \"kod\"   |   Naprawa: kscheck --fix --dry-run")
	}
	fmt.Println(strings.Repeat("=", 74))
}

func confirm(prompt string, yes, dryRun bool) bool {
	if yes || dryRun {
		return true
	}
	fmt.Printf("%s [t/N]: ", prompt)
	var ans string
	_, _ = fmt.Scanln(&ans)
	ans = strings.ToLower(strings.TrimSpace(ans))
	return ans == "t" || ans == "tak" || ans == "y" || ans == "yes"
}

func main() {
	if os.Geteuid() == 0 {
		fmt.Fprintln(os.Stderr, "Blad: NIE uruchamiaj kscheck jako root (sudo)! Aplikacja sama poprosi o haslo przez Polkit (pkexec) tylko gdy bedzie to potrzebne.")
		os.Exit(1)
	}

	var (
		flagVersion       = flag.Bool("version", false, "Wersja programu")
		flagGUI           = flag.Bool("gui", false, "Uruchamia aplikacje okienkowa Qt6/QML (kscheck-gui)")
		flagScan          = flag.Bool("scan", false, "Pelny raport tekstowy")
		flagAuto          = flag.Bool("auto", false, "Szybki Auto Steam Checker (kod wyjscia 0/1/2)")
		flagTests         = flag.Bool("tests", false, "Aktywne rownolegle testy GPU, zapisu, Wayland, Linux Core i sieci")
		flagCore          = flag.Bool("core", false, "Szczegoly Linux Core (CPU, RAM, ZRAM, sched_ext, sysctl, GPU)")
		flagKernelLogs    = flag.Bool("kernel-logs", false, "Podglad ostatnich bledow jadra/GPU (journalctl -k -b)")
		flagFix           = flag.Bool("fix", false, "Bezpieczna auto-naprawa")
		flagAutoFix       = flag.Bool("auto-fix", false, "Alias dla --fix")
		flagCleanCache    = flag.Bool("clean-cache", false, "Kopia zapasowa i odswiezenie cache Steam")
		flagCleanLogs     = flag.Bool("clean-logs", false, "Archiwizacja logow ~/steam-*.log")
		flagArchiveOrphan = flag.Bool("archive-orphans", false, "Archiwizacja osieroconych compatdata (.bak_<data>)")
		flagResetPrefix   = flag.String("reset-prefix", "", "Przenies compatdata/<APPID> do kopii .bak_<data>")
		flagValidate      = flag.String("validate", "", "Uruchom oficjalna weryfikacje steam://validate/<APPID>")
		flagCheckExe      = flag.String("check-exe", "", "Diagnostyka bledu Missing game executable")
		flagDiagnose      = flag.String("diagnose", "", "Analiza wklejonego bledu, kodu lub fragmentu logu")
		flagScanLogs      = flag.Bool("scan-logs", false, "Skanuj oficjalne logi Steam i ~/steam-*.log pod katem bledow")
		flagErrDBStats    = flag.Bool("errdb-stats", false, "Statystyki regul i dekoderow dynamicznych")
		flagRepairRuntimes = flag.Bool("repair-runtimes", false, "Zweryfikuj Steam Linux Runtime + Redist (228980)")
		flagCleanShaders  = flag.Bool("clean-shaders", false, "Przenies shadercache (opcjonalnie --appid) do kopii .bak_<data>")
		flagStopHung      = flag.Bool("stop-hung", false, "Zakoncz wiszace procesy Wine/Proton biezacego uzytkownika (SIGTERM)")
		flagProfiles      = flag.Bool("profiles", false, "Obejscia i profile kompatybilnosci GPU / CPU / Wayland (Steam Launch Options)")
		flagPrivFixes     = flag.Bool("priv-fixes", false, "Lista napraw systemowych (pkexec/sudo)")
		flagRunPrivFix    = flag.String("run-priv-fix", "", "Uruchom pojedyncza naprawe systemowa po ID (przez pkexec/sudo)")
		flagSudoFix       = flag.Bool("sudo-fix", false, "Uruchom zalecane naprawy systemowe (pkexec/sudo)")
		flagCheckUpdate   = flag.Bool("check-update", false, "Sprawdz dostepnosc aktualizacji na GitHub Releases")
		flagUpdate        = flag.Bool("update", false, "Automatyczna aktualizacja z weryfikacja SHA-256")
		flagForceUpdate   = flag.Bool("force-update", false, "Wymus ponowne pobranie najnowszego wydania")
		flagInitConfig    = flag.Bool("init-config", false, "Auto-konfiguracja i zapis config.json")
		flagGetConfig     = flag.Bool("config", false, "Wyswietl aktywna konfiguracje JSON")
		flagSetConfig     = flag.String("set-config", "", "Ustaw klucz=wartosc w config.json")
		flagConfigPath    = flag.Bool("config-path", false, "Wypisz sciezke do config.json")
		flagReportPath    = flag.String("report", "", "Zapisz raport tekstowy do pliku")
		flagExportReport  = flag.Bool("export-report", false, "Zapisz raport w ~/kscheck_raport_<data>.txt")
		flagEncyclopedia  = flag.Bool("encyclopedia", false, "Wyswietl encyklopedie bledow")
		flagInstallDesk   = flag.Bool("install-desktop", false, "Dodaj skrot kscheck do menu aplikacji KDE")
		flagRemoveDesk    = flag.Bool("uninstall-desktop", false, "Usun skrot kscheck z menu aplikacji KDE")
		flagInstallTimer  = flag.Bool("install-timer", false, "Zapisz i opcjonalnie wlacz timer systemd --user")
		flagRemoveTimer   = flag.Bool("uninstall-timer", false, "Usun timer systemd --user")
		flagEnableTimer   = flag.Bool("enable-timer", false, "Z --install-timer: od razu wlacz timer")
		flagAppID         = flag.String("appid", "", "Docelowy AppID (np. dla --clean-cache)")
		flagDoDL          = flag.Bool("do-dl", true, "Z --fix: usuwaj puste downloading/")
		flagDoCompat      = flag.Bool("do-compat", true, "Z --fix: archiwizuj niepelne compatdata/")
		flagDoValidate    = flag.Bool("do-validate", true, "Z --fix: kolejkuj steam://validate/")
		flagDoCache       = flag.Bool("do-cache", false, "Z --fix: odswiez cache Steam")
		flagJSON          = flag.Bool("json", false, "Wyjscie w formacie JSON")
		flagDryRun        = flag.Bool("dry-run", false, "Tryb symulacji — bez zmian na dysku")
		flagYes           = flag.Bool("yes", false, "Bez pytania o potwierdzenie bezpiecznych akcji")
		flagY             = flag.Bool("y", false, "Alias dla --yes")
		flagQuiet         = flag.Bool("quiet", false, "W trybie --auto wypisuj wynik tylko przy UWAGA/BLAD")
		flagNotify        = flag.Bool("notify", false, "Powiadomienie pulpitu (notify-send / kdialog) przy problemach")
		flagNoColor       = flag.Bool("no-color", false, "Wylacz kolory ANSI")
	)
	flag.Parse()

	yes := *flagYes || *flagY
	clr := useColor(*flagNoColor)
	cfg := config.Load()

	if *flagVersion {
		fmt.Printf("kscheck %s\n", types.Version)
		return
	}
	if *flagConfigPath {
		fmt.Println(config.ConfigPath())
		return
	}
	if *flagEncyclopedia {
		if *flagJSON {
			printJSON(encyclopedia)
			return
		}
		for i, item := range encyclopedia {
			fmt.Printf("%d. %s\n   %s\n", i+1, colorize(clr, "36;1", item.Title), item.Summary)
			for _, ln := range item.Body {
				fmt.Printf("   - %s\n", ln)
			}
			fmt.Println()
		}
		return
	}
	if *flagErrDBStats {
		st := errdb.GetStats()
		if *flagJSON {
			printJSON(st)
			return
		}
		fmt.Printf("Reguly kuratorowane: %d | Dekodery dynamiczne: %d rodzin\n", st.CuratedRules, st.DecoderFamilies)
		fmt.Printf("Nazwane slowniki: EResult=%d | HRESULT/DXGI/D3D=%d | NTSTATUS=%d | VkResult=%d | errno=%d | POSIX=%d\n",
			st.SteamEResults, st.NamedHRESULT, st.NamedNTSTATUS, st.NamedVkResults, st.NamedLinuxErrno, st.NamedPOSIXSignals)
		fmt.Printf("Zakres kodow: %s\n", st.NumericCodeSpace)
		return
	}
	if *flagDiagnose != "" {
		matches := errdb.AnalyzeText(*flagDiagnose, "cli")
		st := errdb.GetStats()
		if *flagJSON {
			printJSON(map[string]any{"query": *flagDiagnose, "stats": st, "matches": matches})
			return
		}
		if len(matches) == 0 {
			fmt.Println("Brak bezposredniego dopasowania — wklej pelniejsza linie bledu lub uruchom z PROTON_LOG=1.")
			return
		}
		for _, m := range matches {
			fmt.Printf("[%s] (%s) %s\n", m.Severity, m.Category, m.Title)
			fmt.Printf("  Przyczyna: %s\n", m.Cause)
			for _, s := range m.FixSteps {
				fmt.Printf("  - %s\n", s)
			}
			if m.FixLabel != "" {
				fmt.Printf("  Sugerowana akcja: %s (%s)\n", m.FixLabel, m.FixActionID)
			}
			fmt.Println()
		}
		return
	}
	if *flagScanLogs {
		_, sroot := audit.DetectSteam(cfg.SteamMode, cfg.SteamRoot)
		matches := errdb.ScanSystemLogs(sroot)
		st := errdb.GetStats()
		if *flagJSON {
			printJSON(map[string]any{"stats": st, "matches": matches})
			return
		}
		if len(matches) == 0 {
			fmt.Println("[OK] Nie znaleziono znanych sygnatur bledow w dozwolonych logach Steam / ~/steam-*.log.")
			return
		}
		for _, m := range matches {
			fmt.Printf("[%s] x%d (%s) %s — %s\n", m.Severity, m.Count, m.Source, m.Title, m.Cause)
		}
		return
	}
	if *flagStopHung {
		if confirm("Wyslac SIGTERM do wiszacych procesow Wine / Proton biezacego uzytkownika?", yes, *flagDryRun) {
			res := repair.StopHungProcesses(*flagDryRun)
			if *flagJSON {
				printJSON(res)
			} else {
				for _, r := range res {
					fmt.Printf("[%s] %s\n", r.Level, r.Message)
				}
			}
		}
		return
	}
	if *flagGetConfig {
		printJSON(cfg)
		return
	}
	if *flagSetConfig != "" {
		parts := strings.SplitN(*flagSetConfig, "=", 2)
		if len(parts) != 2 {
			fmt.Fprintln(os.Stderr, "Uzyj formatu: --set-config klucz=wartosc")
			os.Exit(1)
		}
		k, v := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		switch k {
		case "theme":
			cfg.Theme = v
		case "notify_on_issues":
			cfg.NotifyOnIssues = v == "true" || v == "1"
		case "auto_check_updates":
			cfg.AutoCheckUpdates = v == "true" || v == "1"
		case "show_benign_steam_appid":
			cfg.ShowBenignSteamAppID = v == "true" || v == "1"
		case "low_space_warn_gb":
			_, _ = fmt.Sscanf(v, "%d", &cfg.LowSpaceWarnGB)
		case "auto_check_hours":
			_, _ = fmt.Sscanf(v, "%d", &cfg.AutoCheckHours)
		default:
			fmt.Fprintf(os.Stderr, "Nieznany klucz konfiguracji: %s\n", k)
			os.Exit(1)
		}
		ok, msg := config.Save(cfg, *flagDryRun)
		if *flagJSON {
			printJSON(types.ActionResult{OK: ok, Level: "OK", Message: msg})
		} else {
			fmt.Println(msg)
		}
		if !ok {
			os.Exit(1)
		}
		return
	}

	if *flagGUI {
		exe, _ := os.Executable()
		cands := []string{
			filepath.Join(filepath.Dir(exe), "kscheck-gui"),
			filepath.Join(config.LocalBinDir(), "kscheck-gui"),
			filepath.Join(config.AppDataDir(), "kscheck-gui"),
		}
		for _, c := range cands {
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				args := []string{c}
				if *flagDryRun {
					args = append(args, "--dry-run")
				}
				_ = syscall.Exec(c, args, os.Environ())
			}
		}
		fmt.Fprintln(os.Stderr, "Blad: nie znaleziono kscheck-gui. Zainstaluj pelny pakiet przez install.sh.")
		os.Exit(1)
	}

	if *flagCheckUpdate {
		info := updater.Check()
		if *flagJSON {
			printJSON(info)
			return
		}
		if info.Error != "" {
			fmt.Println(colorize(clr, "31;1", "[BLAD]"), info.Error)
			os.Exit(1)
		}
		if info.UpdateAvailable {
			fmt.Printf("%s Dostepna nowa wersja: v%s (obecna: v%s)\n  %s\n  Uruchom: kscheck --update\n",
				colorize(clr, "33;1", "[UPDATE]"), info.LatestVersion, info.CurrentVersion, info.ReleaseURL)
		} else {
			fmt.Printf("%s Masz najnowsza wersje: v%s\n", colorize(clr, "32;1", "[OK]"), info.CurrentVersion)
		}
		return
	}

	if *flagUpdate || *flagForceUpdate {
		res := updater.Apply(*flagDryRun, *flagForceUpdate)
		if *flagJSON {
			printJSON(res)
		} else {
			for _, r := range res {
				fmt.Printf("  [%s] %s\n", r.Level, r.Message)
			}
		}
		for _, r := range res {
			if !r.OK {
				os.Exit(1)
			}
		}
		return
	}

	if *flagInstallDesk {
		ar := repair.InstallDesktopEntry(*flagDryRun)
		if *flagJSON {
			printJSON(ar)
		} else {
			fmt.Printf("[%s] %s\n", ar.Level, ar.Message)
		}
		if !ar.OK {
			os.Exit(1)
		}
		return
	}
	if *flagRemoveDesk {
		ar := repair.UninstallDesktopEntry(*flagDryRun)
		if *flagJSON {
			printJSON(ar)
		} else {
			fmt.Printf("[%s] %s\n", ar.Level, ar.Message)
		}
		return
	}
	if *flagInstallTimer {
		res := repair.InstallSystemdTimer(cfg.AutoCheckHours, *flagEnableTimer, *flagDryRun)
		if *flagJSON {
			printJSON(res)
		} else {
			for _, r := range res {
				fmt.Printf("[%s] %s\n", r.Level, r.Message)
			}
		}
		return
	}
	if *flagRemoveTimer {
		res := repair.UninstallSystemdTimer(*flagDryRun)
		if *flagJSON {
			printJSON(res)
		} else {
			for _, r := range res {
				fmt.Printf("[%s] %s\n", r.Level, r.Message)
			}
		}
		return
	}
	if *flagKernelLogs {
		ok, txt := env.KernelErrorsTail(80)
		if *flagJSON {
			printJSON(types.ActionResult{OK: ok, Level: "INFO", Message: txt})
			return
		}
		fmt.Println(txt)
		return
	}

	if *flagValidate != "" {
		mode, _ := audit.DetectSteam(cfg.SteamMode, cfg.SteamRoot)
		ar := repair.LaunchSteamURI("steam://validate/"+*flagValidate, mode, *flagDryRun)
		if *flagJSON {
			printJSON(ar)
		} else {
			fmt.Printf("[%s] %s\n", ar.Level, ar.Message)
		}
		if !ar.OK {
			os.Exit(1)
		}
		return
	}

	// Pelny audyt (szybki rownolegly skan Go)
	rep := audit.Run(cfg)

	if *flagInitConfig {
		if rep.SteamMode != "" {
			cfg.SteamMode = rep.SteamMode
		}
		if rep.SteamRoot != "" {
			cfg.SteamRoot = rep.SteamRoot
		}
		if cfg.PreferredProton == "" {
			for _, ct := range rep.Env.CustomProtonTools {
				if strings.Contains(strings.ToLower(ct), "cachyos") {
					cfg.PreferredProton = ct
					break
				}
			}
			if cfg.PreferredProton == "" && len(rep.CompatTools) > 0 {
				cfg.PreferredProton = rep.CompatTools[0]
			}
		}
		cfg.NotifyOnIssues = rep.Env.Tools["notify-send"] || rep.Env.Tools["kdialog"]
		cfg.LastScanAt = rep.Timestamp
		cfg.LastHealthScore = rep.HealthScore
		ok, msg := config.Save(cfg, *flagDryRun)
		if *flagJSON {
			printJSON(map[string]any{"ok": ok, "message": msg, "config": cfg, "report": rep})
		} else {
			fmt.Println(colorize(clr, "32;1", "[OK]"), msg)
			printSummary(rep, clr, "", false)
		}
		return
	}

	if *flagCore {
		if *flagJSON {
			printJSON(rep.Env.Core)
			return
		}
		c := rep.Env.Core
		fmt.Println(strings.Repeat("=", 74))
		fmt.Println(colorize(clr, "1", "kscheck — Linux Core"))
		fmt.Println(strings.Repeat("=", 74))
		fmt.Printf("  CPU:      %s (%d watkow, governor: %s)\n", c.CPUModel, c.CPUThreads, c.CPUGovernor)
		fmt.Printf("  sched_ext: %s %s\n", c.SchedExtState, c.SchedExtOps)
		fmt.Printf("  RAM:      %.1f%% uzyte (%s wolne / %s)\n", c.MemUsedPct, formatBytes(c.MemAvailBytes), formatBytes(c.MemTotalBytes))
		fmt.Printf("  Swap:     %s (ZRAM: %v)\n", formatBytes(c.SwapTotalBytes), c.ZramActive)
		fmt.Printf("  nofile:   soft=%d hard=%d (unlimited=%v)\n", c.NofileSoft, c.NofileHard, c.NofileUnlimited)
		if c.MaxMapCount != nil {
			fmt.Printf("  vm.max_map_count: %d\n", *c.MaxMapCount)
		}
		if c.SplitLockMitigate != nil {
			fmt.Printf("  split_lock_mitigate: %d\n", *c.SplitLockMitigate)
		}
		if c.InotifyMaxWatches != nil {
			fmt.Printf("  inotify.max_user_watches: %d\n", *c.InotifyMaxWatches)
		}
		if c.UsernsClone != nil {
			fmt.Printf("  unprivileged_userns_clone: %d\n", *c.UsernsClone)
		}
		if c.TransparentHugepage != "" {
			fmt.Printf("  THP:      %s\n", c.TransparentHugepage)
		}
		fmt.Printf("  fstrim.timer: %s | Polkit agent: %s\n", c.FstrimTimerActive, c.PolkitAgent)
		fmt.Printf("  CPU ISA:  SSE4.2=%v AVX=%v AVX2=%v AVX-512=%v\n", c.HasSSE42, c.HasAVX, c.HasAVX2, c.HasAVX512)
		for _, g := range c.GPUs {
			if g.VRAMBytes > 0 {
				fmt.Printf("  GPU: %s -> %s (%s, VRAM: %s)\n", g.Card, g.Vendor, g.Driver, formatBytes(g.VRAMBytes))
			} else {
				fmt.Printf("  GPU: %s -> %s (%s)\n", g.Card, g.Vendor, g.Driver)
			}
		}
		fmt.Println(strings.Repeat("=", 74))
		return
	}

	if *flagProfiles {
		if *flagJSON {
			printJSON(rep.CompatProfiles)
			return
		}
		fmt.Println(strings.Repeat("=", 74))
		fmt.Println(colorize(clr, "1", "kscheck — Obejscia i profile kompatybilnosci GPU / CPU / Wayland"))
		fmt.Println(strings.Repeat("=", 74))
		for _, p := range rep.CompatProfiles {
			tag := p.Category
			if p.Recommended {
				tag = colorize(clr, "32;1", "ZALECANE") + " | " + p.Category
			}
			fmt.Printf("  [%s] %s\n", tag, colorize(clr, "1", p.Title))
			fmt.Printf("     Kiedy: %s\n", p.WhenToUse)
			if p.LaunchOption != "" {
				fmt.Printf("     Opcja Steam: %s\n", colorize(clr, "36", p.LaunchOption))
			}
			if p.KernelHint != "" {
				fmt.Printf("     Wskazowka:   %s\n", p.KernelHint)
			}
			if p.Caveat != "" {
				fmt.Printf("     Uwaga: %s\n", p.Caveat)
			}
			fmt.Println()
		}
		return
	}

	if *flagTests {
		res := tests.RunAll(&rep)
		if *flagJSON {
			printJSON(res)
		} else {
			fmt.Println(strings.Repeat("=", 74))
			fmt.Println(colorize(clr, "1", "kscheck — Aktywne testy systemu, GPU, Linux Core i Steam"))
			fmt.Println(strings.Repeat("=", 74))
			for _, t := range res {
				fmt.Printf("  [%-5s] %-36s %s (%d ms)\n", t.Status, t.Name, t.Summary, t.DurationMs)
			}
			fmt.Println(strings.Repeat("=", 74))
		}
		for _, t := range res {
			if t.Status == "BLAD" {
				os.Exit(2)
			}
		}
		for _, t := range res {
			if t.Status == "UWAGA" {
				os.Exit(1)
			}
		}
		return
	}

	if *flagCheckExe != "" {
		res := audit.DiagnoseMissingExe(*flagCheckExe, &rep)
		if *flagJSON {
			printJSON(res)
			if !res.Exists {
				os.Exit(2)
			}
			return
		}
		for _, f := range res.Findings {
			fmt.Printf("  [%-5s] %s\n", f.Severity, f.Message)
		}
		if res.MatchedAppID != "" {
			fmt.Printf("\n  Weryfikacja: steam://validate/%s\n", res.MatchedAppID)
		}
		if !res.Exists {
			os.Exit(2)
		}
		return
	}

	if *flagPrivFixes {
		printJSON(rep.PrivilegedFixes)
		return
	}

	if *flagRunPrivFix != "" {
		for _, pf := range rep.PrivilegedFixes {
			if pf.ID == *flagRunPrivFix {
				usePk := os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
				ar := repair.RunPrivilegedFix(pf, usePk, *flagDryRun)
				if *flagJSON {
					printJSON(ar)
				} else {
					fmt.Printf("[%s] %s\n", ar.Level, ar.Message)
				}
				if !ar.OK {
					os.Exit(1)
				}
				return
			}
		}
		ar := types.ActionResult{OK: false, Level: "BLAD", Message: "Nieznane ID naprawy systemowej: " + *flagRunPrivFix}
		if *flagJSON {
			printJSON(ar)
		} else {
			fmt.Println(ar.Message)
		}
		os.Exit(1)
	}

	if *flagSudoFix {
		var needed []types.PrivilegedFix
		for _, pf := range rep.PrivilegedFixes {
			if pf.Needed {
				needed = append(needed, pf)
			}
		}
		if len(rep.PrivilegedFixes) == 0 {
			fmt.Println("[OK] Brak dostepnych napraw systemowych.")
			return
		}
		for _, pf := range rep.PrivilegedFixes {
			lbl := "OPCJONALNE"
			if pf.Needed {
				lbl = "ZALECANE"
			}
			fmt.Printf("  [%s] %s\n         cmd: %s\n", lbl, pf.Title, pf.Preview)
		}
		if len(needed) == 0 {
			fmt.Println("\nWszystkie zalecane ustawienia systemowe sa juz OK.")
			return
		}
		if confirm(fmt.Sprintf("\nUruchomic %d zalecanych napraw (poprosi o haslo)?", len(needed)), yes, *flagDryRun) {
			usePk := os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
			for _, pf := range needed {
				ar := repair.RunPrivilegedFix(pf, usePk, *flagDryRun)
				fmt.Printf("[%s] %s\n", ar.Level, ar.Message)
			}
		}
		return
	}

	if *flagCleanCache {
		if confirm("Przeniesc cache Steam do kopii .bak?", yes, *flagDryRun) {
			res := repair.CleanCache(&rep, *flagAppID, *flagDryRun)
			if *flagJSON {
				printJSON(res)
			} else {
				for _, r := range res {
					fmt.Printf("[%s] %s\n", r.Level, r.Message)
				}
			}
		}
		return
	}
	if *flagCleanShaders {
		prompt := "Przeniesc shadercache Steam do kopii .bak?"
		if *flagAppID != "" {
			prompt = "Przeniesc shadercache/" + *flagAppID + " do kopii .bak?"
		}
		if confirm(prompt, yes, *flagDryRun) {
			res := repair.CleanShaderCache(&rep, *flagAppID, *flagDryRun)
			if *flagJSON {
				printJSON(res)
			} else {
				for _, r := range res {
					fmt.Printf("[%s] %s\n", r.Level, r.Message)
				}
			}
		}
		return
	}
	if *flagRepairRuntimes {
		if confirm("Wyslac oficjalna weryfikacje Steam Linux Runtime + Redist (228980)?", yes, *flagDryRun) {
			res := repair.RepairRuntimes(&rep, *flagDryRun)
			if *flagJSON {
				printJSON(res)
			} else {
				for _, r := range res {
					fmt.Printf("[%s] %s\n", r.Level, r.Message)
				}
			}
		}
		return
	}
	if *flagResetPrefix != "" {
		if confirm("Przeniesc compatdata/"+*flagResetPrefix+" do kopii .bak?", yes, *flagDryRun) {
			res := repair.ResetPrefix(&rep, *flagResetPrefix, cfg.SkipAppIDs, *flagDryRun)
			if *flagJSON {
				printJSON(res)
			} else {
				for _, r := range res {
					fmt.Printf("[%s] %s\n", r.Level, r.Message)
				}
			}
		}
		return
	}
	if *flagArchiveOrphan {
		if confirm("Przeniesc osierocone compatdata do kopii .bak?", yes, *flagDryRun) {
			res := repair.ArchiveOrphanCompat(&rep, *flagDryRun)
			if *flagJSON {
				printJSON(res)
			} else {
				for _, r := range res {
					fmt.Printf("[%s] %s\n", r.Level, r.Message)
				}
			}
		}
		return
	}
	if *flagCleanLogs && !*flagFix && !*flagAutoFix {
		if confirm(fmt.Sprintf("Zarchiwizowac %d logow ~/steam-*.log?", len(rep.Env.ProtonLogs)), yes, *flagDryRun) {
			res := repair.ArchiveLogs(rep.Env.ProtonLogs, *flagDryRun)
			if *flagJSON {
				printJSON(res)
			} else {
				for _, r := range res {
					fmt.Printf("[%s] %s\n", r.Level, r.Message)
				}
			}
		}
		return
	}
	if *flagExportReport {
		out := filepath.Join(config.HomeDir(), "kscheck_raport_"+repair.Stamp()+".txt")
		tp, _ := saveReportFiles(rep, out, *flagDryRun)
		if *flagJSON {
			printJSON(types.ActionResult{OK: true, Level: "OK", Message: tp})
		} else {
			fmt.Println("Zapisano raport:", tp)
		}
		return
	}

	if *flagFix || *flagAutoFix {
		if !*flagJSON {
			printSummary(rep, clr, "", false)
			fmt.Printf("Plan: puste downloading=%d | niepelne compatdata=%d | weryfikacje=%d | cache=%v | archiwum logow=%v\n",
				len(rep.Fixes.EmptyDownloadDirs), len(rep.Fixes.IncompleteCompatDirs), len(rep.Fixes.ValidateIDs), *flagDoCache, *flagCleanLogs)
			if !confirm("Wykonac powyzsze bezpieczne akcje naprawcze?", yes, *flagDryRun) {
				fmt.Println("Anulowano.")
				return
			}
		}
		res := repair.ExecuteFixQueue(&rep, *flagDoDL, *flagDoCompat, *flagDoValidate, *flagDoCache, *flagCleanLogs, *flagDryRun)
		if *flagJSON {
			printJSON(res)
		} else {
			for _, r := range res.Logs {
				fmt.Printf("  [%s] %s\n", r.Level, r.Message)
			}
			fmt.Printf("\nPodsumowanie: naprawiono=%d | weryfikacje=%d | pominieto=%d | bledy=%d\n",
				res.Fixed, res.Queued, res.Skipped, res.Failed)
		}
		if res.Failed > 0 {
			os.Exit(2)
		}
		if res.Skipped > 0 {
			os.Exit(1)
		}
		return
	}

	txtP, _ := saveReportFiles(rep, *flagReportPath, *flagDryRun)
	if *flagJSON {
		printJSON(rep)
		return
	}
	if *flagScan {
		fmt.Print(formatReportText(rep))
		return
	}
	// Domyslnie szybki podsumowujacy check (lub auto z kodem wyjscia)
	printSummary(rep, clr, txtP, *flagQuiet)
	if *flagAuto && *flagNotify && rep.HealthScore < 100 && !*flagDryRun {
		repair.SendNotification(
			fmt.Sprintf("kscheck: %s (%d/100)", rep.Status, rep.HealthScore),
			fmt.Sprintf("OK: %d | UWAGA: %d | BLAD: %d", rep.CntOK, rep.CntWarn, rep.CntFail),
			rep.CntFail > 0,
		)
	}
	if *flagAuto {
		if rep.CntFail > 0 {
			os.Exit(2)
		}
		if rep.CntWarn > 0 {
			os.Exit(1)
		}
	}
	_ = exec.ErrNotFound
}
