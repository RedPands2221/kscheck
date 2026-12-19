package repair

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/RedPands2221/kscheck/internal/audit"
	"github.com/RedPands2221/kscheck/internal/config"
	"github.com/RedPands2221/kscheck/internal/env"
	"github.com/RedPands2221/kscheck/internal/types"
)

func Stamp() string {
	return time.Now().Format("20060102_150405")
}

func SafeBackupMove(src, ts string, dryRun bool) types.ActionResult {
	if _, err := os.Lstat(src); err != nil {
		return types.ActionResult{OK: true, Level: "INFO", Message: "Pominieto (nie istnieje): " + src}
	}
	dst := src + ".bak_" + ts
	if _, err := os.Lstat(dst); err == nil {
		return types.ActionResult{OK: false, Level: "UWAGA", Message: "Cel kopii juz istnieje: " + dst}
	}
	if dryRun {
		return types.ActionResult{OK: true, Level: "OK", Message: fmt.Sprintf("[DRY-RUN] mv %s -> %s", src, dst)}
	}
	if err := os.Rename(src, dst); err != nil {
		return types.ActionResult{OK: false, Level: "BLAD", Message: "Blad przenoszenia " + src + ": " + err.Error()}
	}
	return types.ActionResult{OK: true, Level: "OK", Message: "Zarchiwizowano: " + dst}
}

func SafeRemoveEmptyDir(dir string, dryRun bool) types.ActionResult {
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return types.ActionResult{OK: true, Level: "INFO", Message: "Pominieto (nie istnieje): " + dir}
	}
	if !audit.IsDirEmpty(dir) {
		return types.ActionResult{OK: false, Level: "UWAGA", Message: "Katalog nie jest pusty — pomijam: " + dir}
	}
	if dryRun {
		return types.ActionResult{OK: true, Level: "OK", Message: "[DRY-RUN] rmdir -- " + dir}
	}
	if err := os.Remove(dir); err != nil {
		return types.ActionResult{OK: false, Level: "BLAD", Message: "Blad rmdir " + dir + ": " + err.Error()}
	}
	return types.ActionResult{OK: true, Level: "OK", Message: "Usunieto pusty katalog: " + dir}
}

func LaunchSteamURI(uri, steamMode string, dryRun bool) types.ActionResult {
	if dryRun {
		return types.ActionResult{OK: true, Level: "OK", Message: "[DRY-RUN] " + uri}
	}
	var cmd *exec.Cmd
	if steamMode == "flatpak" && env.Which("flatpak") {
		cmd = exec.Command("flatpak", "run", "com.valvesoftware.Steam", uri)
	} else if env.Which("steam") {
		cmd = exec.Command("steam", uri)
	} else if env.Which("xdg-open") {
		cmd = exec.Command("xdg-open", uri)
	} else {
		return types.ActionResult{OK: false, Level: "BLAD", Message: "Brak steam/flatpak/xdg-open. Otworz recznie: " + uri}
	}
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	if err := cmd.Start(); err != nil {
		return types.ActionResult{OK: false, Level: "BLAD", Message: "Nie udalo sie uruchomic Steam: " + err.Error()}
	}
	_ = cmd.Process.Release()
	return types.ActionResult{OK: true, Level: "OK", Message: "Wyslano do Steam: " + uri}
}

func ListCacheTargets(rep *types.AuditReport, appid string) []string {
	var out []string
	if rep.SteamRoot != "" {
		for _, rel := range []string{"config/htmlcache", "htmlcache", "appcache/httpcache", "appcache/appinfo.vdf"} {
			p := filepath.Join(rep.SteamRoot, rel)
			if _, err := os.Stat(p); err == nil {
				out = append(out, p)
			}
		}
	}
	if appid != "" {
		for _, g := range rep.Games {
			if g.AppID == appid && g.ShaderCachePath != "" {
				if st, err := os.Stat(g.ShaderCachePath); err == nil && st.IsDir() {
					out = append(out, g.ShaderCachePath)
					break
				}
			}
		}
	}
	return out
}

func CleanCache(rep *types.AuditReport, appid string, dryRun bool) []types.ActionResult {
	if rep.SteamRunning && !dryRun {
		return []types.ActionResult{{OK: false, Level: "UWAGA", Message: "Najpierw calkowicie zamknij Steam (Steam -> Zakoncz)."}}
	}
	targets := ListCacheTargets(rep, appid)
	if len(targets) == 0 {
		return []types.ActionResult{{OK: true, Level: "INFO", Message: "Brak elementow cache do odswiezenia."}}
	}
	ts := Stamp()
	out := make([]types.ActionResult, 0, len(targets))
	for _, t := range targets {
		out = append(out, SafeBackupMove(t, ts, dryRun))
	}
	return out
}

func ResetPrefix(rep *types.AuditReport, appid string, skipIDs []string, dryRun bool) []types.ActionResult {
	for _, s := range skipIDs {
		if s == appid {
			return []types.ActionResult{{OK: false, Level: "UWAGA", Message: "AppID " + appid + " jest chroniony (pomijany w auto-naprawie)."}}
		}
	}
	if rep.SteamRunning && !dryRun {
		return []types.ActionResult{{OK: false, Level: "UWAGA", Message: "Najpierw calkowicie zamknij Steam (Steam -> Zakoncz)."}}
	}
	ts := Stamp()
	var out []types.ActionResult
	for _, lib := range rep.Libraries {
		cp := filepath.Join(lib.Path, "steamapps", "compatdata", appid)
		if _, err := os.Lstat(cp); err == nil {
			out = append(out, SafeBackupMove(cp, ts, dryRun))
		}
	}
	if len(out) == 0 {
		return []types.ActionResult{{OK: true, Level: "INFO", Message: "Nie znaleziono prefiksu compatdata/" + appid}}
	}
	return out
}

func ArchiveOrphanCompat(rep *types.AuditReport, dryRun bool) []types.ActionResult {
	if len(rep.Fixes.OrphanCompatDirs) == 0 {
		return []types.ActionResult{{OK: true, Level: "INFO", Message: "Brak osieroconych prefiksow compatdata."}}
	}
	if rep.SteamRunning && !dryRun {
		return []types.ActionResult{{OK: false, Level: "UWAGA", Message: "Najpierw calkowicie zamknij Steam (Steam -> Zakoncz)."}}
	}
	ts := Stamp()
	out := make([]types.ActionResult, 0, len(rep.Fixes.OrphanCompatDirs))
	for _, o := range rep.Fixes.OrphanCompatDirs {
		if o.AppID == types.DefaultSpacewarSkipID {
			continue
		}
		out = append(out, SafeBackupMove(o.Path, ts, dryRun))
	}
	return out
}

func moveFileCrossFS(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Remove(src)
}

func ArchiveLogs(logs []types.ProtonLog, dryRun bool) []types.ActionResult {
	if len(logs) == 0 {
		return []types.ActionResult{{OK: true, Level: "INFO", Message: "Brak logow ~/steam-*.log do archiwizacji."}}
	}
	dest := filepath.Join(config.StateDir(), "logs_archive_"+Stamp())
	if dryRun {
		return []types.ActionResult{{OK: true, Level: "OK", Message: fmt.Sprintf("[DRY-RUN] Przenioslbym %d logow do %s", len(logs), dest)}}
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Blad tworzenia archiwum: " + err.Error()}}
	}
	var out []types.ActionResult
	for _, lg := range logs {
		if err := moveFileCrossFS(lg.Path, filepath.Join(dest, lg.Name)); err != nil {
			out = append(out, types.ActionResult{OK: false, Level: "BLAD", Message: "Blad przenoszenia " + lg.Name + ": " + err.Error()})
		} else {
			out = append(out, types.ActionResult{OK: true, Level: "OK", Message: "Zarchiwizowano: " + lg.Name})
		}
	}
	return out
}

func ExecuteFixQueue(rep *types.AuditReport, doDL, doCompat, doVal, doCache, doLogs, dryRun bool) types.FixRunResult {
	res := types.FixRunResult{Logs: []types.ActionResult{}}
	ts := Stamp()

	if doDL && len(rep.Fixes.EmptyDownloadDirs) > 0 {
		if rep.SteamRunning && !dryRun {
			res.Logs = append(res.Logs, types.ActionResult{OK: false, Level: "UWAGA", Message: fmt.Sprintf("Pominieto %d pustych downloading/ — zamknij Steam i powtorz.", len(rep.Fixes.EmptyDownloadDirs))})
			res.Skipped += len(rep.Fixes.EmptyDownloadDirs)
		} else {
			for _, d := range rep.Fixes.EmptyDownloadDirs {
				ar := SafeRemoveEmptyDir(d, dryRun)
				res.Logs = append(res.Logs, ar)
				if ar.OK {
					res.Fixed++
				} else {
					res.Failed++
				}
			}
		}
	}
	if doCompat && len(rep.Fixes.IncompleteCompatDirs) > 0 {
		if rep.SteamRunning && !dryRun {
			res.Logs = append(res.Logs, types.ActionResult{OK: false, Level: "UWAGA", Message: fmt.Sprintf("Pominieto %d niepelnych compatdata/ — zamknij Steam i powtorz.", len(rep.Fixes.IncompleteCompatDirs))})
			res.Skipped += len(rep.Fixes.IncompleteCompatDirs)
		} else {
			for _, c := range rep.Fixes.IncompleteCompatDirs {
				ar := SafeBackupMove(c.Path, ts, dryRun)
				ar.Message = fmt.Sprintf("[%s] %s", c.AppID, ar.Message)
				res.Logs = append(res.Logs, ar)
				if ar.OK {
					res.Fixed++
				} else {
					res.Failed++
				}
			}
		}
	}
	if doVal && len(rep.Fixes.ValidateIDs) > 0 {
		for i, v := range rep.Fixes.ValidateIDs {
			if i > 0 && !dryRun {
				time.Sleep(1500 * time.Millisecond)
			}
			ar := LaunchSteamURI("steam://validate/"+v.AppID, rep.SteamMode, dryRun)
			ar.Message = fmt.Sprintf("[%s] %s -> %s", v.AppID, v.Reason, ar.Message)
			res.Logs = append(res.Logs, ar)
			if ar.OK {
				res.Queued++
			} else {
				res.Failed++
			}
		}
	}
	if doCache {
		for _, ar := range CleanCache(rep, "", dryRun) {
			res.Logs = append(res.Logs, ar)
			if ar.OK {
				res.Fixed++
			} else {
				res.Skipped++
			}
		}
	}
	if doLogs && len(rep.Env.ProtonLogs) > 0 {
		for _, ar := range ArchiveLogs(rep.Env.ProtonLogs, dryRun) {
			res.Logs = append(res.Logs, ar)
			if ar.OK {
				res.Fixed++
			} else {
				res.Failed++
			}
		}
	}
	return res
}

func RunPrivilegedFix(fix types.PrivilegedFix, usePkexec, dryRun bool) types.ActionResult {
	if len(fix.Argv) == 0 {
		return types.ActionResult{OK: false, Level: "BLAD", Message: "Pusta definicja naprawy systemowej."}
	}
	if dryRun {
		elev := "sudo"
		if usePkexec {
			elev = "pkexec"
		}
		return types.ActionResult{OK: true, Level: "OK", Message: fmt.Sprintf("[DRY-RUN] (%s) %s", elev, fix.Preview)}
	}
	elev := ""
	if usePkexec && env.Which("pkexec") {
		elev = "pkexec"
	} else if env.Which("sudo") {
		elev = "sudo"
	} else if env.Which("pkexec") {
		elev = "pkexec"
	}
	if elev == "" {
		return types.ActionResult{OK: false, Level: "BLAD", Message: "Brak pkexec ani sudo w systemie."}
	}
	args := append([]string{}, fix.Argv...)
	rc, out, errOut := env.SafeRun(180*time.Second, elev, args...)
	if rc == 0 {
		return types.ActionResult{OK: true, Level: "OK", Message: fmt.Sprintf("[%s] Wykonano: %s", elev, fix.Title)}
	}
	if rc == 126 || rc == 127 {
		return types.ActionResult{OK: false, Level: "UWAGA", Message: fmt.Sprintf("[%s] Anulowano autoryzacje hasla.", elev)}
	}
	msg := strings.TrimSpace(errOut)
	if msg == "" {
		msg = strings.TrimSpace(out)
	}
	if len(msg) > 400 {
		msg = msg[:400]
	}
	return types.ActionResult{OK: false, Level: "BLAD", Message: fmt.Sprintf("[%s] Blad (%d): %s", elev, rc, msg)}
}

func SendNotification(title, body string, urgent bool) {
	if env.Which("notify-send") {
		urg := "normal"
		if urgent {
			urg = "critical"
		}
		_, _, _ = env.SafeRun(3*time.Second, "notify-send", "-a", types.AppName, "-u", urg, title, body)
	} else if env.Which("kdialog") {
		_, _, _ = env.SafeRun(3*time.Second, "kdialog", "--title", title, "--passivepopup", body, "8")
	}
}

func DesktopEntryPath() string {
	return filepath.Join(config.DataRoot(), "applications", types.AppName+".desktop")
}

func InstallDesktopEntry(dryRun bool) types.ActionResult {
	p := DesktopEntryPath()
	icon := filepath.Join(config.DataRoot(), "icons", "hicolor", "scalable", "apps", types.AppName+".svg")
	guiBin := filepath.Join(config.LocalBinDir(), types.AppName+"-gui")
	execCmd := types.AppName + "-gui"
	if _, err := os.Stat(guiBin); err == nil {
		execCmd = guiBin
	}
	iconVal := "steam"
	if _, err := os.Stat(icon); err == nil {
		iconVal = icon
	}
	body := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=kscheck
GenericName=Steam & Proton Repair
Comment=Szybka diagnostyka (Go), testy GPU/Linux Core, auto-aktualizacja i bezpieczna naprawa Steam / Proton
Exec=%s
Icon=%s
Terminal=false
Categories=System;Utility;Game;
Keywords=steam;proton;repair;vulkan;cachyos;kde;wayland;go;
`, execCmd, iconVal)
	if dryRun {
		return types.ActionResult{OK: true, Level: "OK", Message: "[DRY-RUN] Zapisalbym skrot KDE: " + p}
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return types.ActionResult{OK: false, Level: "BLAD", Message: err.Error()}
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		return types.ActionResult{OK: false, Level: "BLAD", Message: err.Error()}
	}
	return types.ActionResult{OK: true, Level: "OK", Message: "Dodano do menu aplikacji KDE: " + p}
}

func UninstallDesktopEntry(dryRun bool) types.ActionResult {
	p := DesktopEntryPath()
	if _, err := os.Stat(p); err != nil {
		return types.ActionResult{OK: true, Level: "INFO", Message: "Skrot KDE nie istnieje."}
	}
	if dryRun {
		return types.ActionResult{OK: true, Level: "OK", Message: "[DRY-RUN] Usunalbym: " + p}
	}
	if err := os.Remove(p); err != nil {
		return types.ActionResult{OK: false, Level: "BLAD", Message: err.Error()}
	}
	return types.ActionResult{OK: true, Level: "OK", Message: "Usunieto skrot KDE: " + p}
}

func InstallSystemdTimer(hours int, enable, dryRun bool) []types.ActionResult {
	if hours < 1 {
		hours = 6
	}
	dir := filepath.Join(config.HomeDir(), ".config", "systemd", "user")
	svcP := filepath.Join(dir, types.AppName+".service")
	tmrP := filepath.Join(dir, types.AppName+".timer")
	if dryRun {
		return []types.ActionResult{{OK: true, Level: "OK", Message: "[DRY-RUN] Utworzylbym " + svcP + " i " + tmrP}}
	}
	svc := fmt.Sprintf(`[Unit]
Description=kscheck — Auto Steam / Proton Health Check

[Service]
Type=oneshot
ExecStart=%%h/.local/bin/kscheck --auto --quiet --notify
`)
	tmr := fmt.Sprintf(`[Unit]
Description=Uruchamia kscheck co %d godz.

[Timer]
OnBootSec=5min
OnUnitActiveSec=%dh
Persistent=true

[Install]
WantedBy=timers.target
`, hours, hours)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: err.Error()}}
	}
	if err := os.WriteFile(svcP, []byte(svc), 0o644); err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: err.Error()}}
	}
	if err := os.WriteFile(tmrP, []byte(tmr), 0o644); err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: err.Error()}}
	}
	out := []types.ActionResult{
		{OK: true, Level: "OK", Message: "Zapisano: " + svcP},
		{OK: true, Level: "OK", Message: "Zapisano: " + tmrP},
	}
	if enable && env.Which("systemctl") {
		rc1, _, e1 := env.SafeRun(5*time.Second, "systemctl", "--user", "daemon-reload")
		rc2, _, e2 := env.SafeRun(5*time.Second, "systemctl", "--user", "enable", "--now", types.AppName+".timer")
		if rc1 == 0 && rc2 == 0 {
			out = append(out, types.ActionResult{OK: true, Level: "OK", Message: "Wlaczono timer systemd --user."})
		} else {
			out = append(out, types.ActionResult{OK: false, Level: "UWAGA", Message: "Nie udalo sie wlaczyc timera: " + strings.TrimSpace(e1+" "+e2)})
		}
	}
	return out
}

func UninstallSystemdTimer(dryRun bool) []types.ActionResult {
	dir := filepath.Join(config.HomeDir(), ".config", "systemd", "user")
	svcP := filepath.Join(dir, types.AppName+".service")
	tmrP := filepath.Join(dir, types.AppName+".timer")
	if dryRun {
		return []types.ActionResult{{OK: true, Level: "OK", Message: "[DRY-RUN] Usunalbym " + svcP + " i " + tmrP}}
	}
	if env.Which("systemctl") {
		_, _, _ = env.SafeRun(5*time.Second, "systemctl", "--user", "disable", "--now", types.AppName+".timer")
	}
	var out []types.ActionResult
	for _, p := range []string{svcP, tmrP} {
		if _, err := os.Stat(p); err == nil {
			if err := os.Remove(p); err != nil {
				out = append(out, types.ActionResult{OK: false, Level: "BLAD", Message: err.Error()})
			} else {
				out = append(out, types.ActionResult{OK: true, Level: "OK", Message: "Usunieto: " + p})
			}
		}
	}
	if env.Which("systemctl") {
		_, _, _ = env.SafeRun(5*time.Second, "systemctl", "--user", "daemon-reload")
	}
	if len(out) == 0 {
		return []types.ActionResult{{OK: true, Level: "INFO", Message: "Brak timera systemd do usuniecia."}}
	}
	return out
}

func RepairRuntimes(rep *types.AuditReport, dryRun bool) []types.ActionResult {
	baseIDs := []struct {
		id   string
		name string
	}{
		{types.SteamworksRedistAppID, "Steamworks Common Redistributables"},
		{"1070560", "Steam Linux Runtime 1.0 (scout)"},
		{"1391110", "Steam Linux Runtime 2.0 (soldier)"},
		{"1628350", "Steam Linux Runtime 3.0 (sniper)"},
	}
	installed := map[string]string{}
	if rep != nil {
		for _, g := range rep.Games {
			installed[g.AppID] = g.Name
		}
	}
	targets := make([]struct{ id, name string }, 0, 6)
	seen := map[string]bool{}
	for _, b := range baseIDs {
		if _, ok := installed[b.id]; ok || len(installed) == 0 {
			targets = append(targets, b)
			seen[b.id] = true
		}
	}
	// Dolacz zainstalowane nowsze Steam Linux Runtime (np. 4183110 = 4.0)
	if rep != nil {
		for _, g := range rep.Games {
			if seen[g.AppID] || g.AppID == types.DefaultSpacewarSkipID {
				continue
			}
			if strings.HasPrefix(g.Name, "Steam Linux Runtime") {
				targets = append(targets, struct{ id, name string }{g.AppID, g.Name})
				seen[g.AppID] = true
			}
		}
	}
	if len(targets) == 0 {
		targets = baseIDs
	}
	out := make([]types.ActionResult, 0, len(targets))
	for i, t := range targets {
		if i > 0 && !dryRun {
			time.Sleep(1200 * time.Millisecond)
		}
		ar := LaunchSteamURI("steam://validate/"+t.id, rep.SteamMode, dryRun)
		ar.Message = fmt.Sprintf("[%s] %s -> %s", t.id, t.name, ar.Message)
		out = append(out, ar)
	}
	return out
}

func CleanShaderCache(rep *types.AuditReport, appid string, dryRun bool) []types.ActionResult {
	if rep.SteamRunning && !dryRun {
		return []types.ActionResult{{OK: false, Level: "UWAGA", Message: "Najpierw calkowicie zamknij Steam (Steam -> Zakoncz)."}}
	}
	if appid == types.DefaultSpacewarSkipID {
		return []types.ActionResult{{OK: false, Level: "UWAGA", Message: "AppID 480 jest pomijany."}}
	}
	var targets []string
	seen := map[string]bool{}
	for _, lib := range rep.Libraries {
		scRoot := filepath.Join(lib.Path, "steamapps", "shadercache")
		if appid != "" {
			p := filepath.Join(scRoot, appid)
			if st, err := os.Stat(p); err == nil && st.IsDir() && !seen[p] {
				seen[p] = true
				targets = append(targets, p)
			}
			continue
		}
		entries, err := os.ReadDir(scRoot)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || e.Name() == types.DefaultSpacewarSkipID {
				continue
			}
			if _, err := strconv.Atoi(e.Name()); err != nil {
				continue
			}
			p := filepath.Join(scRoot, e.Name())
			if !seen[p] {
				seen[p] = true
				targets = append(targets, p)
			}
		}
	}
	if len(targets) == 0 {
		return []types.ActionResult{{OK: true, Level: "INFO", Message: "Brak katalogow shadercache do odswiezenia."}}
	}
	ts := Stamp()
	out := make([]types.ActionResult, 0, len(targets))
	for _, t := range targets {
		out = append(out, SafeBackupMove(t, ts, dryRun))
	}
	return out
}

func matchHungTarget(cmdline []byte) (bool, string) {
	if len(cmdline) == 0 {
		return false, ""
	}
	parts := strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00")
	if len(parts) == 0 {
		return false, ""
	}
	base0 := filepath.Base(parts[0])
	joined := strings.Join(parts, " ")
	if base0 == "wineserver" || base0 == "wineserver64" {
		return true, "wineserver"
	}
	if base0 == "steam-runtime-supervisor" {
		return true, "steam-runtime-supervisor"
	}
	if strings.Contains(joined, "/proton ") && strings.Contains(strings.ToLower(joined), "waitforexitandrun") {
		return true, "proton"
	}
	return false, ""
}

// StopHungProcesses wysyla bezpiecznie SIGTERM wylacznie do procesow Wine/Proton obecnego uzytkownika.
func StopHungProcesses(dryRun bool) []types.ActionResult {
	myUID := os.Getuid()
	myPID := os.Getpid()
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Nie mozna odczytac /proc: " + err.Error()}}
	}
	var found []struct {
		pid  int
		kind string
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == myPID || pid <= 1 {
			continue
		}
		pdir := filepath.Join("/proc", e.Name())
		info, err := os.Stat(pdir)
		if err != nil {
			continue
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || int(st.Uid) != myUID {
			continue
		}
		b, err := os.ReadFile(filepath.Join(pdir, "cmdline"))
		if err != nil {
			continue
		}
		if matched, kind := matchHungTarget(b); matched {
			found = append(found, struct {
				pid  int
				kind string
			}{pid: pid, kind: kind})
		}
	}
	if len(found) == 0 {
		return []types.ActionResult{{OK: true, Level: "INFO", Message: "Nie wykryto wiszacych procesow Wine / Proton / supervisor."}}
	}
	out := make([]types.ActionResult, 0, len(found))
	for _, f := range found {
		if dryRun {
			out = append(out, types.ActionResult{OK: true, Level: "OK", Message: fmt.Sprintf("[DRY-RUN] Wyslalbym SIGTERM do PID %d (%s)", f.pid, f.kind)})
			continue
		}
		if err := syscall.Kill(f.pid, syscall.SIGTERM); err != nil {
			out = append(out, types.ActionResult{OK: false, Level: "UWAGA", Message: fmt.Sprintf("Nie udalo sie zakonczyc PID %d (%s): %s", f.pid, f.kind, err.Error())})
		} else {
			out = append(out, types.ActionResult{OK: true, Level: "OK", Message: fmt.Sprintf("Wyslano SIGTERM do PID %d (%s)", f.pid, f.kind)})
		}
	}
	return out
}
