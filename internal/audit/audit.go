package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/RedPands2221/kscheck/internal/config"
	"github.com/RedPands2221/kscheck/internal/env"
	"github.com/RedPands2221/kscheck/internal/errdb"
	"github.com/RedPands2221/kscheck/internal/profiles"
	"github.com/RedPands2221/kscheck/internal/types"
	"github.com/RedPands2221/kscheck/internal/vdf"
)

var windowsFS = map[string]bool{
	"ntfs": true, "ntfs3": true, "fuseblk": true,
	"exfat": true, "vfat": true, "fat": true, "fat32": true, "msdos": true,
}

func IsWindowsFS(fs string) bool {
	return windowsFS[strings.ToLower(strings.TrimSpace(fs))]
}

func IsDirEmpty(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	return len(entries) == 0
}

func DirSizeBounded(path string, maxEntries int) uint64 {
	var total uint64
	count := 0
	stack := []string{path}
	for len(stack) > 0 && count < maxEntries {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		entries, err := os.ReadDir(cur)
		if err != nil {
			continue
		}
		for _, e := range entries {
			count++
			if count >= maxEntries {
				break
			}
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			full := filepath.Join(cur, e.Name())
			if e.IsDir() {
				stack = append(stack, full)
			} else if info, err := e.Info(); err == nil {
				total += uint64(info.Size())
			}
		}
	}
	return total
}

func DescribeStateFlags(raw string) string {
	if raw == "" {
		return "nieznany (?)"
	}
	sf, err := strconv.Atoi(raw)
	if err != nil {
		return fmt.Sprintf("nieznany (%s)", raw)
	}
	if sf == 4 {
		return "4 (w pelni zainstalowana)"
	}
	var parts []string
	if sf&4 != 0 {
		parts = append(parts, "zainstalowana")
	}
	if sf&2 != 0 {
		parts = append(parts, "wymagana aktualizacja")
	}
	if sf&32 != 0 {
		parts = append(parts, "aktualizacja/staging")
	}
	if sf&512 != 0 {
		parts = append(parts, "wstrzymana")
	}
	if sf&1024 != 0 {
		parts = append(parts, "rozpoczeta/w kolejce")
	}
	if len(parts) == 0 {
		return fmt.Sprintf("%d (niepelna instalacja)", sf)
	}
	return fmt.Sprintf("%d (%s)", sf, strings.Join(parts, ", "))
}

func DetectSteam(prefMode, prefRoot string) (string, string) {
	home := config.HomeDir()
	if prefRoot != "" {
		rp := prefRoot
		if strings.HasPrefix(rp, "~/") {
			rp = filepath.Join(home, rp[2:])
		}
		if st, err := os.Stat(filepath.Join(rp, "steamapps")); err == nil && st.IsDir() {
			mode := prefMode
			if mode != "native" && mode != "flatpak" && mode != "snap" {
				mode = "native"
			}
			if real, err := filepath.EvalSymlinks(rp); err == nil {
				return mode, real
			}
			return mode, rp
		}
	}
	type cand struct{ mode, path string }
	cands := []cand{
		{"native", filepath.Join(home, ".local", "share", "Steam")},
		{"native", filepath.Join(home, ".steam", "steam")},
		{"flatpak", filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam")},
		{"snap", filepath.Join(home, "snap", "steam", "common", ".local", "share", "Steam")},
	}
	if prefMode == "native" || prefMode == "flatpak" || prefMode == "snap" {
		sort.SliceStable(cands, func(i, j int) bool {
			return (cands[i].mode == prefMode) && (cands[j].mode != prefMode)
		})
	}
	for _, c := range cands {
		if st, err := os.Stat(filepath.Join(c.path, "steamapps")); err == nil && st.IsDir() {
			if real, err := filepath.EvalSymlinks(c.path); err == nil {
				return c.mode, real
			}
			return c.mode, c.path
		}
	}
	return "", ""
}

func ListLibraries(steamRoot string) []string {
	if steamRoot == "" {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	addLib := func(c string) {
		if c == "" {
			return
		}
		if st, err := os.Stat(filepath.Join(c, "steamapps")); err != nil || !st.IsDir() {
			return
		}
		real, err := filepath.EvalSymlinks(c)
		if err != nil {
			real = c
		}
		if !seen[real] {
			seen[real] = true
			out = append(out, real)
		}
	}
	addLib(steamRoot)
	data, err := vdf.ReadFile(filepath.Join(steamRoot, "steamapps", "libraryfolders.vdf"))
	if err == nil {
		if lf := vdf.GetMap(data, "libraryfolders"); lf != nil {
			keys := make([]string, 0, len(lf))
			for k := range lf {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				switch val := lf[k].(type) {
				case map[string]any:
					if p := vdf.GetString(val, "path"); p != "" {
						addLib(strings.ReplaceAll(p, `\\`, `\`))
					}
				case string:
					if _, err := strconv.Atoi(k); err == nil {
						addLib(strings.ReplaceAll(val, `\\`, `\`))
					}
				}
			}
		}
	}
	return out
}

func IsSteamRunning() bool {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err == nil && strings.TrimSpace(string(b)) == "steam" {
			return true
		}
	}
	return false
}

func findActiveProtonProcesses() []string {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var lines []string
	for _, e := range entries {
		if !e.IsDir() || len(lines) >= 8 {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "cmdline"))
		if err != nil || len(b) == 0 {
			continue
		}
		cl := strings.TrimSpace(strings.ReplaceAll(string(b), "\x00", " "))
		if strings.Contains(cl, "wineserver") || strings.Contains(cl, "/proton ") ||
			strings.Contains(cl, "/reaper SteamLaunch") || strings.Contains(cl, "steam-runtime-supervisor") {
			ln := e.Name() + " " + cl
			if len(ln) > 140 {
				ln = ln[:140]
			}
			lines = append(lines, ln)
		}
	}
	return lines
}

func FindBadOwnerShallow(root string, uid int, maxDepth int) string {
	info, err := os.Lstat(root)
	if err != nil {
		return ""
	}
	if statT, ok := info.Sys().(*syscall.Stat_t); ok && int(statT.Uid) != uid {
		return root
	}
	if !info.IsDir() {
		return ""
	}
	type item struct {
		path  string
		depth int
	}
	q := []item{{root, 0}}
	checked := 0
	for len(q) > 0 && checked < 1500 {
		cur := q[0]
		q = q[1:]
		if cur.depth >= maxDepth {
			continue
		}
		entries, err := os.ReadDir(cur.path)
		if err != nil {
			continue
		}
		for _, e := range entries {
			checked++
			if checked >= 1500 {
				break
			}
			full := filepath.Join(cur.path, e.Name())
			li, err := os.Lstat(full)
			if err != nil {
				continue
			}
			if statT, ok := li.Sys().(*syscall.Stat_t); ok && int(statT.Uid) != uid {
				return full
			}
			if li.IsDir() && cur.depth+1 < maxDepth {
				q = append(q, item{full, cur.depth + 1})
			}
		}
	}
	return ""
}

func findSteamAppIDFiles(gamePath string, maxDepth int) []types.AppIDFile {
	type item struct {
		path  string
		depth int
	}
	q := []item{{gamePath, 0}}
	var out []types.AppIDFile
	scanned := 0
	for len(q) > 0 && scanned < 4000 {
		cur := q[0]
		q = q[1:]
		entries, err := os.ReadDir(cur.path)
		if err != nil {
			continue
		}
		for _, e := range entries {
			scanned++
			if scanned >= 4000 {
				break
			}
			full := filepath.Join(cur.path, e.Name())
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			if strings.EqualFold(e.Name(), "steam_appid.txt") && !e.IsDir() {
				b, err := os.ReadFile(full)
				val := "<nieczytane>"
				if err == nil {
					re := regexp.MustCompile(`\s+`)
					val = re.ReplaceAllString(string(b), "")
				}
				out = append(out, types.AppIDFile{Path: full, Value: val})
			} else if cur.depth < maxDepth && e.IsDir() {
				q = append(q, item{full, cur.depth + 1})
			}
		}
	}
	return out
}

func safeUser(s string) bool {
	ok, _ := regexp.MatchString(`^[a-zA-Z0-9._-]+$`, s)
	return ok
}

func isAllowedChownPath(target, steamRoot string, libs []types.LibraryInfo) bool {
	rp, err := filepath.EvalSymlinks(target)
	if err != nil {
		rp = filepath.Clean(target)
	}
	if rp == "/" || rp == "/home" {
		return false
	}
	roots := make([]string, 0, len(libs)+1)
	if steamRoot != "" {
		if r, err := filepath.EvalSymlinks(steamRoot); err == nil {
			roots = append(roots, r)
		} else {
			roots = append(roots, filepath.Clean(steamRoot))
		}
	}
	for _, l := range libs {
		if r, err := filepath.EvalSymlinks(l.Path); err == nil {
			roots = append(roots, r)
		} else {
			roots = append(roots, filepath.Clean(l.Path))
		}
	}
	for _, r := range roots {
		if rp == r || strings.HasPrefix(rp, r+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func BuildPrivilegedFixes(rep *types.AuditReport) []types.PrivilegedFix {
	fixes := make([]types.PrivilegedFix, 0, 8)
	e := rep.Env
	c := e.Core
	u, g := rep.User, rep.Group

	if c.MaxMapCount != nil && *c.MaxMapCount < 2147483642 {
		cmd := "printf 'vm.max_map_count=2147483642\\n' > /etc/sysctl.d/99-kscheck-gaming.conf && sysctl --system"
		fixes = append(fixes, types.PrivilegedFix{
			ID: "vm_max_map_count", Title: "Ustaw vm.max_map_count = 2147483642", Category: "BEZPIECZNE",
			Reason: "Zapobiega crashom pamieci w DX12 / Unreal Engine / Proton.",
			Current: strconv.FormatInt(*c.MaxMapCount, 10), Target: "2147483642",
			Needed: *c.MaxMapCount < 1048576, Preview: cmd, Argv: []string{"/bin/sh", "-c", cmd},
		})
	}
	if c.SplitLockMitigate != nil && *c.SplitLockMitigate != 0 {
		cmd := "printf 'kernel.split_lock_mitigate=0\\n' > /etc/sysctl.d/99-kscheck-splitlock.conf && sysctl --system"
		fixes = append(fixes, types.PrivilegedFix{
			ID: "split_lock", Title: "Wylacz kernel.split_lock_mitigate (0)", Category: "GAMING",
			Reason: "Opcjonalny tuning jadra — zmniejsza przyciecia (micro-stutter) w czesci gier Wine/Proton.",
			Current: strconv.Itoa(*c.SplitLockMitigate), Target: "0",
			Needed: false, Preview: cmd, Argv: []string{"/bin/sh", "-c", cmd},
		})
	}
	if c.InotifyMaxWatches != nil && *c.InotifyMaxWatches < 524288 {
		cmd := "printf 'fs.inotify.max_user_watches=524288\\n' > /etc/sysctl.d/99-kscheck-inotify.conf && sysctl --system"
		fixes = append(fixes, types.PrivilegedFix{
			ID: "inotify_watches", Title: "Zwieksz fs.inotify.max_user_watches = 524288", Category: "BEZPIECZNE",
			Reason: "Przydatne dla mod managerow, duzych bibliotek i launcherow gier.",
			Current: strconv.FormatInt(*c.InotifyMaxWatches, 10), Target: "524288",
			Needed: false, Preview: cmd, Argv: []string{"/bin/sh", "-c", cmd},
		})
	}
	if c.UsernsClone != nil && *c.UsernsClone == 0 {
		cmd := "printf 'kernel.unprivileged_userns_clone=1\\n' > /etc/sysctl.d/99-kscheck-userns.conf && sysctl --system"
		fixes = append(fixes, types.PrivilegedFix{
			ID: "userns_clone", Title: "Wlacz kernel.unprivileged_userns_clone = 1", Category: "BEZPIECZNE",
			Reason: "Wymagane przez Steam Linux Runtime (pressure-vessel / bwrap).",
			Current: "0", Target: "1",
			Needed: true, Preview: cmd, Argv: []string{"/bin/sh", "-c", cmd},
		})
	}
	if safeUser(u) && !c.NofileUnlimited && c.NofileHard < 1048576 {
		cmd := fmt.Sprintf("printf '%s hard nofile 1048576\\n%s soft nofile 524288\\n' > /etc/security/limits.d/99-kscheck-nofile.conf", u, u)
		fixes = append(fixes, types.PrivilegedFix{
			ID: "nofile_limit", Title: "Podnies limit nofile (Proton esync)", Category: "BEZPIECZNE",
			Reason: "Zapobiega zawieszeniom i bledom esync po przelogowaniu.",
			Current: strconv.FormatUint(c.NofileHard, 10), Target: "1048576",
			Needed: c.NofileHard < 524288, Preview: cmd, Argv: []string{"/bin/sh", "-c", cmd},
		})
	}
	if safeUser(u) && len(e.DRINodes) > 0 && !e.DRIRWOK {
		fixes = append(fixes, types.PrivilegedFix{
			ID: "gpu_groups", Title: fmt.Sprintf("Dodaj '%s' do grup video i render", u), Category: "UPRAWNIENIA",
			Reason: "Brak uprawnien rw do /dev/dri/renderD* (wymaga przelogowania).",
			Current: "brak rw", Target: "video,render", Needed: true,
			Preview: fmt.Sprintf("usermod -aG video,render %s", u),
			Argv:    []string{"usermod", "-aG", "video,render", u},
		})
	}
	if safeUser(u) && safeUser(g) {
		seen := map[string]bool{}
		var targets []string
		addT := func(t string) {
			if t == "" || seen[t] || !isAllowedChownPath(t, rep.SteamRoot, rep.Libraries) {
				return
			}
			seen[t] = true
			targets = append(targets, t)
		}
		if rep.SteamRoot != "" && FindBadOwnerShallow(rep.SteamRoot, os.Getuid(), 2) != "" {
			addT(rep.SteamRoot)
		}
		for _, lib := range rep.Libraries {
			if !lib.OwnerOK {
				addT(filepath.Join(lib.Path, "steamapps"))
			}
		}
		for _, gm := range rep.Games {
			if !gm.CompatOwnerOK && gm.CompatPath != "" {
				addT(gm.CompatPath)
			}
			if !gm.PermsOK && gm.GamePath != "" {
				addT(gm.GamePath)
			}
		}
		for i, t := range targets {
			fixes = append(fixes, types.PrivilegedFix{
				ID: fmt.Sprintf("chown_%d", i+1), Title: "Przywroc wlasciciela: " + filepath.Base(t), Category: "UPRAWNIENIA",
				Reason:  "Wykryto pliki nienalezace do " + u + ": " + t,
				Current: "obcy uid", Target: u + ":" + g, Needed: true,
				Preview: fmt.Sprintf(`chown -R %s:%s "%s"`, u, g, t),
				Argv:    []string{"chown", "-R", u + ":" + g, t},
			})
		}
	}
	if c.FstrimTimerActive == "disabled" || c.FstrimTimerActive == "static" {
		fixes = append(fixes, types.PrivilegedFix{
			ID: "fstrim_timer", Title: "Wlacz cotygodniowy TRIM dla dyskow SSD (fstrim.timer)", Category: "BEZPIECZNE",
			Reason: "Utrzymuje wysokie predkosci zapisu SSD przy duzych aktualizacjach gier.",
			Current: c.FstrimTimerActive, Target: "enabled", Needed: false,
			Preview: "systemctl enable --now fstrim.timer",
			Argv:    []string{"systemctl", "enable", "--now", "fstrim.timer"},
		})
	}
	if (len(e.VulkanICDs) == 0 || !e.Tools["vulkaninfo"]) && rep.SteamMode != "flatpak" {
		var argv []string
		switch e.PkgManager {
		case "pacman":
			argv = []string{"pacman", "-S", "--needed", "--noconfirm", "vulkan-icd-loader", "lib32-vulkan-icd-loader", "vulkan-tools"}
		case "dnf":
			argv = []string{"dnf", "install", "-y", "vulkan-loader", "vulkan-tools", "mesa-vulkan-drivers"}
		case "apt":
			argv = []string{"apt-get", "install", "-y", "libvulkan1", "mesa-vulkan-drivers", "vulkan-tools"}
		case "zypper":
			argv = []string{"zypper", "--non-interactive", "install", "libvulkan1", "vulkan-tools"}
		}
		if len(argv) > 0 {
			fixes = append(fixes, types.PrivilegedFix{
				ID: "install_vulkan", Title: "Zainstaluj pakiety Vulkan i vulkaninfo", Category: "PAKIETY",
				Reason: "Brak sterownikow Vulkan ICD lub narzedzia vulkaninfo.",
				Needed: len(e.VulkanICDs) == 0, Preview: strings.Join(argv, " "), Argv: argv,
			})
		}
	}
	if !e.Tools["gamemoderun"] || !e.Tools["mangohud"] {
		var argv []string
		switch e.PkgManager {
		case "pacman":
			argv = []string{"pacman", "-S", "--needed", "--noconfirm", "gamemode", "mangohud"}
		case "dnf":
			argv = []string{"dnf", "install", "-y", "gamemode", "mangohud"}
		case "apt":
			argv = []string{"apt-get", "install", "-y", "gamemode", "mangohud"}
		}
		if len(argv) > 0 {
			fixes = append(fixes, types.PrivilegedFix{
				ID: "install_gametools", Title: "Zainstaluj GameMode + MangoHud", Category: "PAKIETY",
				Reason: "Opcjonalne narzedzia do wydajnosci i podgladu FPS/GPU.",
				Needed: false, Preview: strings.Join(argv, " "), Argv: argv,
			})
		}
	}
	return fixes
}

func Run(cfg types.Config) types.AuditReport {
	t0 := time.Now()
	uid, uname, gname := env.CurrentUser()
	skip := map[string]bool{types.DefaultSpacewarSkipID: true}
	for _, id := range cfg.SkipAppIDs {
		skip[id] = true
	}
	warnGB := float64(cfg.LowSpaceWarnGB)
	if warnGB < 1 {
		warnGB = 10
	}
	failGB := float64(cfg.LowSpaceFailGB)
	if failGB < 1 || failGB > warnGB {
		failGB = 2
	}

	mode, sroot := DetectSteam(cfg.SteamMode, cfg.SteamRoot)

	// Rownolegly start skanowania logow + env.Detect zanim przejdziemy do bibliotek
	var logMatches []types.ErrMatch
	var envInfo types.EnvironmentInfo
	var preWG sync.WaitGroup
	preWG.Add(2)
	go func() {
		defer preWG.Done()
		logMatches = errdb.ScanSystemLogs(sroot)
	}()
	go func() {
		defer preWG.Done()
		envInfo = env.Detect(sroot, mode)
	}()

	rep := types.AuditReport{
		Version:   types.Version,
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
		User:      uname, Group: gname,
		SteamMode: mode, SteamRoot: sroot,
		SteamRunning:    IsSteamRunning(),
		ActiveProcesses: findActiveProtonProcesses(),
		CompatTools:     []string{},
		Libraries:       []types.LibraryInfo{},
		Games:           []types.GameInfo{},
		Issues:          []types.Issue{},
		Fixes: types.FixQueue{
			EmptyDownloadDirs:    []string{},
			IncompleteCompatDirs: []types.CompatTarget{},
			OrphanCompatDirs:     []types.OrphanCompat{},
			ValidateIDs:          []types.ValidateTarget{},
			ManualCommands:       []types.ManualCmd{},
			BrokenSymlinks:       []string{},
		},
	}

	var mu sync.Mutex
	seenVal := map[string]bool{}

	addIssue := func(sev, cat, msg, rem, appid string) {
		mu.Lock()
		defer mu.Unlock()
		rep.Issues = append(rep.Issues, types.Issue{Severity: sev, Category: cat, Message: msg, Remediation: rem, AppID: appid})
		switch sev {
		case "OK":
			rep.CntOK++
		case "UWAGA":
			rep.CntWarn++
		case "BLAD":
			rep.CntFail++
		}
	}
	addVal := func(appid, reason string) {
		if appid == "" || skip[appid] {
			return
		}
		for _, r := range appid {
			if r < '0' || r > '9' {
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if !seenVal[appid] {
			seenVal[appid] = true
			rep.Fixes.ValidateIDs = append(rep.Fixes.ValidateIDs, types.ValidateTarget{AppID: appid, Reason: reason})
		}
	}
	addManual := func(desc, cmd string) {
		mu.Lock()
		defer mu.Unlock()
		for _, m := range rep.Fixes.ManualCommands {
			if m.Desc == desc && m.Cmd == cmd {
				return
			}
		}
		rep.Fixes.ManualCommands = append(rep.Fixes.ManualCommands, types.ManualCmd{Desc: desc, Cmd: cmd})
	}

	if sroot == "" {
		addIssue("BLAD", "Steam", "Nie wykryto instalacji Steam (natywna / Flatpak / Snap).", "Zainstaluj Steam lub ustaw steam_root w config.json.", "")
	} else {
		addIssue("OK", "Steam", fmt.Sprintf("Steam (%s): %s", mode, sroot), "", "")
		if bad := FindBadOwnerShallow(sroot, uid, 2); bad != "" {
			addIssue("BLAD", "Uprawnienia", fmt.Sprintf("Plik w katalogu Steam nie nalezy do '%s': %s", uname, bad), "Uzyj naprawy systemowej chown przez pkexec/sudo.", "")
			addManual("Przywroc wlasciciela katalogu Steam:", fmt.Sprintf(`sudo chown -R "%s:%s" "%s"`, uname, gname, sroot))
		} else {
			addIssue("OK", "Uprawnienia", "Wlasciciel katalogu glownego Steam OK.", "", "")
		}
	}

	libPaths := ListLibraries(sroot)
	// Rownolegle skanowanie wszystkich bibliotek i gier
	type libScanOut struct {
		lib    types.LibraryInfo
		games  []types.GameInfo
		tools  []string
		redist bool
		empty  []string
		compat []types.CompatTarget
		orphan []types.OrphanCompat
		syms   []string
	}
	results := make([]libScanOut, len(libPaths))
	var wg sync.WaitGroup
	for i, lp := range libPaths {
		wg.Add(1)
		go func(idx int, libPath string) {
			defer wg.Done()
			sa := filepath.Join(libPath, "steamapps")
			fst, opts, tot, free, pct := env.FSInfo(libPath)
			li := types.LibraryInfo{
				Path: libPath, FSType: fst, MountOpts: opts,
				TotalBytes: tot, FreeBytes: free, UsedPct: pct,
				BrokenSymlinks: []string{}, Notes: []string{}, Status: "OK",
			}
			label := fmt.Sprintf("biblioteka #%d", idx+1)
			if fst != "" && IsWindowsFS(fst) {
				li.Status = "BLAD"
				msg := fmt.Sprintf("System plikow '%s' (%s) nie jest natywny dla Linuksa — czesto psuje Proton.", fst, libPath)
				li.Notes = append(li.Notes, msg)
				addIssue("BLAD", "Dysk", msg, "Przenies biblioteke na ext4 lub btrfs.", "")
			} else if fst != "" {
				addIssue("OK", "Dysk", fmt.Sprintf("System plikow %s (%s)", fst, label), "", "")
			}
			optSet := map[string]bool{}
			for _, o := range strings.Split(opts, ",") {
				optSet[strings.TrimSpace(o)] = true
			}
			if optSet["ro"] {
				li.Status = "BLAD"
				msg := "Partycja tylko do odczytu (ro): " + libPath
				li.Notes = append(li.Notes, msg)
				addIssue("BLAD", "Dysk", msg, "Sprawdz /etc/fstab oraz stan dysku.", "")
			}
			if optSet["noexec"] {
				li.Status = "BLAD"
				msg := "Partycja z flaga 'noexec': " + libPath + " — blokuje uruchamianie gier."
				li.Notes = append(li.Notes, msg)
				addIssue("BLAD", "Dysk", msg, "Zamien 'noexec' na 'exec' w /etc/fstab.", "")
			}
			if opts != "" && !optSet["ro"] && !optSet["noexec"] {
				addIssue("OK", "Dysk", "Flagi montowania OK ("+label+")", "", "")
			}
			freeGB := float64(free) / (1024 * 1024 * 1024)
			if tot > 0 {
				if freeGB < failGB {
					li.Status = "BLAD"
					msg := fmt.Sprintf("Krytycznie malo miejsca: %.1f GB na %s", freeGB, libPath)
					li.Notes = append(li.Notes, msg)
					addIssue("BLAD", "Dysk", msg, "Zwolnij miejsce na dysku.", "")
				} else if freeGB < warnGB {
					if li.Status == "OK" {
						li.Status = "UWAGA"
					}
					msg := fmt.Sprintf("Malo wolnego miejsca: %.1f GB na %s (zalecane >= %.0f GB)", freeGB, libPath, warnGB)
					li.Notes = append(li.Notes, msg)
					addIssue("UWAGA", "Dysk", msg, "", "")
				} else {
					addIssue("OK", "Dysk", fmt.Sprintf("Wolne miejsce OK: %.1f GB (%s)", freeGB, label), "", "")
				}
			}
			li.RWXOK = syscall.Access(sa, 0x7) == nil
			if !li.RWXOK {
				li.Status = "BLAD"
				addIssue("BLAD", "Uprawnienia", "Brak uprawnien rwx do "+sa, "", "")
			} else {
				addIssue("OK", "Uprawnienia", "Uprawnienia rwx OK ("+label+")", "", "")
			}
			if bad := FindBadOwnerShallow(sa, uid, 1); bad != "" {
				li.OwnerOK = false
				li.BadOwnerSample = bad
				li.Status = "BLAD"
				addIssue("BLAD", "Uprawnienia", fmt.Sprintf("Obcy wlasciciel w %s: %s", sa, bad), "", "")
				addManual("Przywroc wlasciciela "+sa+":", fmt.Sprintf(`sudo chown -R "%s:%s" "%s"`, uname, gname, sa))
			} else {
				li.OwnerOK = true
			}

			out := libScanOut{lib: li}
			for _, sub := range []string{"compatdata", "common"} {
				sp := filepath.Join(sa, sub)
				entries, err := os.ReadDir(sp)
				if err != nil {
					continue
				}
				for _, e := range entries {
					if e.Type()&os.ModeSymlink != 0 {
						full := filepath.Join(sp, e.Name())
						if _, err := os.Stat(full); err != nil {
							out.lib.BrokenSymlinks = append(out.lib.BrokenSymlinks, full)
							out.syms = append(out.syms, full)
							if out.lib.Status == "OK" {
								out.lib.Status = "UWAGA"
							}
							addIssue("UWAGA", "Symlinki", "Uszkodzony symlink: "+full, "Sprawdz czy dysk zewnetrzny jest podpiety.", "")
						}
					}
				}
			}

			manifests, _ := filepath.Glob(filepath.Join(sa, "appmanifest_*.acf"))
			sort.Strings(manifests)
			knownIDs := map[string]bool{}
			for _, mf := range manifests {
				base := filepath.Base(mf)
				appid := strings.TrimSuffix(strings.TrimPrefix(base, "appmanifest_"), ".acf")
				knownIDs[appid] = true
				data, err := vdf.ReadFile(mf)
				if err != nil {
					g := types.GameInfo{
						AppID: appid, Name: "Uszkodzony manifest (" + appid + ")", Library: libPath,
						ManifestPath: mf, Status: "BLAD", Issues: []string{"[BLAD] " + err.Error()},
						SteamAppIDFiles: []types.AppIDFile{},
					}
					addIssue("BLAD", "Manifest", fmt.Sprintf("Pusty/uszkodzony manifest: %s (%s)", mf, err.Error()), "Zweryfikuj pliki w Steam.", appid)
					addVal(appid, "Uszkodzony manifest")
					out.games = append(out.games, g)
					continue
				}
				as := vdf.GetMap(data, "AppState")
				if as == nil {
					as = data
				}
				name := vdf.GetString(as, "name")
				if name == "" {
					name = "AppID " + appid
				}
				idir := vdf.GetString(as, "installdir")
				sf := vdf.GetString(as, "StateFlags")
				sodStr := vdf.GetString(as, "SizeOnDisk")
				sod, _ := strconv.ParseUint(sodStr, 10, 64)
				if appid == types.SteamworksRedistAppID {
					out.redist = true
				}
				isTool := strings.HasPrefix(name, "Proton") || strings.HasPrefix(name, "Steam Linux Runtime")
				if isTool {
					out.tools = append(out.tools, fmt.Sprintf("%s (%s)", name, appid))
				}
				gpath := ""
				if idir != "" {
					gpath = filepath.Join(sa, "common", idir)
				}
				g := types.GameInfo{
					AppID: appid, Name: name, Library: libPath, InstallDir: idir, GamePath: gpath,
					ManifestPath: mf, StateFlags: sf, StateDesc: DescribeStateFlags(sf),
					SizeOnDisk: sod, IsCompatTool: isTool, Status: "OK", PermsOK: true, CompatOwnerOK: true,
					SteamAppIDFiles: []types.AppIDFile{}, Issues: []string{},
				}
				gi := func(sev, msg, rem string) {
					g.Issues = append(g.Issues, fmt.Sprintf("[%s] %s", sev, msg))
					if sev == "BLAD" {
						g.Status = "BLAD"
					} else if sev == "UWAGA" && g.Status == "OK" {
						g.Status = "UWAGA"
					}
					addIssue(sev, "Gra", msg, rem, appid)
				}
				if idir == "" {
					gi("UWAGA", fmt.Sprintf("Manifest '%s' (%s) nie ma pola installdir.", name, appid), "Zweryfikuj pliki w Steam.")
					addVal(appid, name+" (brak installdir)")
					out.games = append(out.games, g)
					continue
				}
				if sf != "" && sf != "4" {
					gi("UWAGA", fmt.Sprintf("'%s' (%s): StateFlags=%s", name, appid, g.StateDesc), "Dokoncz aktualizacje lub zweryfikuj w Steam.")
					addVal(appid, fmt.Sprintf("%s (StateFlags=%s)", name, sf))
				}
				dlDir := filepath.Join(sa, "downloading", appid)
				if st, err := os.Stat(dlDir); err == nil && st.IsDir() {
					g.DownloadingDir = dlDir
					g.DownloadingEmpty = IsDirEmpty(dlDir)
					if sf == "4" && g.DownloadingEmpty {
						gi("UWAGA", fmt.Sprintf("Pusty pozostaly katalog downloading/%s ('%s')", appid, name), "Auto-naprawa usunie go przez rmdir przy zamknietym Steam.")
						out.empty = append(out.empty, dlDir)
					} else {
						gi("UWAGA", fmt.Sprintf("Niedokonczone pobieranie downloading/%s ('%s')", appid, name), "Wznow pobieranie w Steam.")
						addVal(appid, name+" (niedokonczone pobieranie)")
					}
				}
				if st, err := os.Stat(gpath); err != nil || !st.IsDir() {
					gi("UWAGA", fmt.Sprintf("Brak katalogu gry '%s' (%s): %s", name, appid, gpath), "Sprawdz dysk lub zweryfikuj pliki.")
					addVal(appid, name+" (brak katalogu gry)")
				} else {
					g.DirExists = true
					g.DirEmpty = IsDirEmpty(gpath)
					sfInt, _ := strconv.Atoi(sf)
					isPausedOrActive := (sfInt & (512 | 1024)) != 0
					if g.DirEmpty || sod == 0 {
						if isPausedOrActive {
							gi("UWAGA", fmt.Sprintf("Pobieranie wstrzymane/w toku dla '%s' (%s).", name, appid), "Wznow pobieranie w Steam.")
						} else {
							gi("BLAD", fmt.Sprintf("Pusta instalacja '%s' (%s) — ryzyko 'Missing game executable'.", name, appid), "Wlacz Proton (Zgodnosc) i zweryfikuj pliki.")
						}
						addVal(appid, name+" (niepelna/pusta instalacja)")
					}
					g.PermsOK = syscall.Access(gpath, 0x5) == nil // R_OK|X_OK
					if !g.PermsOK {
						gi("BLAD", fmt.Sprintf("Brak uprawnien r/x do '%s' (%s)", name, appid), "")
						addManual("Przywroc wlasciciela '"+name+"':", fmt.Sprintf(`sudo chown -R "%s:%s" "%s"`, uname, gname, gpath))
					}
					afFiles := findSteamAppIDFiles(gpath, 4)
					if afFiles != nil {
						g.SteamAppIDFiles = afFiles
					}
					for _, af := range afFiles {
						if af.Value == appid {
							if cfg.ShowBenignSteamAppID {
								addIssue("INFO", "AppID", fmt.Sprintf("Poprawny steam_appid.txt (%s) w '%s'", appid, name), "", appid)
							}
						} else {
							v := af.Value
							if v == "" {
								v = "pusty"
							}
							gi("UWAGA", fmt.Sprintf("Niezgodny steam_appid.txt w '%s' (%s): wartosc '%s'", name, appid, v), "Zweryfikuj pliki w Steam.")
							addVal(appid, name+" (niezgodny steam_appid.txt)")
						}
					}
				}
				cp := filepath.Join(sa, "compatdata", appid)
				if li, err := os.Lstat(cp); err == nil {
					g.CompatPath = cp
					if li.Mode()&os.ModeSymlink != 0 {
						if _, err := os.Stat(cp); err != nil {
							gi("BLAD", fmt.Sprintf("Uszkodzony symlink compatdata/%s ('%s')", appid, name), "")
						}
					} else if li.IsDir() {
						dc, err1 := os.Stat(filepath.Join(cp, "pfx", "drive_c"))
						dd, err2 := os.Stat(filepath.Join(cp, "pfx", "dosdevices"))
						if err1 != nil || !dc.IsDir() || err2 != nil || !dd.IsDir() {
							g.CompatIncomplete = true
							if skip[appid] {
								addIssue("INFO", "Proton", fmt.Sprintf("compatdata/%s (pominiety AppID) niepelny — bez auto-naprawy.", appid), "", appid)
							} else {
								gi("UWAGA", fmt.Sprintf("Niepelny prefiks compatdata/%s ('%s')", appid, name), "Auto-naprawa przeniesie do .bak_<data>.")
								out.compat = append(out.compat, types.CompatTarget{AppID: appid, Path: cp})
							}
						}
						if bad := FindBadOwnerShallow(cp, uid, 2); bad != "" {
							g.CompatOwnerOK = false
							gi("BLAD", fmt.Sprintf("Obcy wlasciciel w compatdata/%s: %s", appid, bad), "")
							addManual("Przywroc wlasciciela compatdata/"+appid+":", fmt.Sprintf(`sudo chown -R "%s:%s" "%s"`, uname, gname, cp))
						}
					}
				}
				sc := filepath.Join(sa, "shadercache", appid)
				if st, err := os.Stat(sc); err == nil && st.IsDir() {
					g.ShaderCachePath = sc
				}
				out.games = append(out.games, g)
			}

			// Osierocone compatdata (np. po odinstalowanych grach, pomijamy 480 i narzedzia)
			cdRoot := filepath.Join(sa, "compatdata")
			if entries, err := os.ReadDir(cdRoot); err == nil {
				for _, e := range entries {
					if !e.IsDir() {
						continue
					}
					id := e.Name()
					if _, err := strconv.Atoi(id); err != nil || knownIDs[id] || id == "0" || skip[id] {
						continue
					}
					full := filepath.Join(cdRoot, id)
					sz := DirSizeBounded(full, 2000)
					out.orphan = append(out.orphan, types.OrphanCompat{
						AppID: id, Path: full, SizeBytes: sz, Library: libPath,
					})
				}
			}
			results[idx] = out
		}(i, lp)
	}
	wg.Wait()
	preWG.Wait()
	rep.Env = envInfo

	for _, r := range results {
		rep.Libraries = append(rep.Libraries, r.lib)
		rep.Games = append(rep.Games, r.games...)
		rep.CompatTools = append(rep.CompatTools, r.tools...)
		if r.redist {
			rep.SteamworksRedistInstalled = true
		}
		rep.Fixes.EmptyDownloadDirs = append(rep.Fixes.EmptyDownloadDirs, r.empty...)
		rep.Fixes.IncompleteCompatDirs = append(rep.Fixes.IncompleteCompatDirs, r.compat...)
		rep.Fixes.OrphanCompatDirs = append(rep.Fixes.OrphanCompatDirs, r.orphan...)
		rep.Fixes.BrokenSymlinks = append(rep.Fixes.BrokenSymlinks, r.syms...)
	}

	// Srodowisko Linux Core / GPU / Wayland / CachyOS
	e := rep.Env
	c := e.Core
	if e.HomeTotalBytes > 0 {
		hFreeGB := float64(e.HomeFreeBytes) / (1024 * 1024 * 1024)
		if hFreeGB < failGB {
			addIssue("BLAD", "Srodowisko", fmt.Sprintf("Krytycznie malo miejsca w HOME: %.1f GB", hFreeGB), "Zwolnij miejsce w katalogu domowym.", "")
		} else if hFreeGB < warnGB {
			addIssue("UWAGA", "Srodowisko", fmt.Sprintf("Malo wolnego miejsca w HOME: %.1f GB (zalecane >= %.0f GB)", hFreeGB, warnGB), "", "")
		} else {
			addIssue("OK", "Srodowisko", fmt.Sprintf("Wolne miejsce w HOME OK: %.1f GB", hFreeGB), "", "")
		}
	}
	if c.NofileUnlimited || c.NofileHard >= 524288 {
		val := strconv.FormatUint(c.NofileHard, 10)
		if c.NofileUnlimited {
			val = "unlimited"
		}
		addIssue("OK", "Linux Core", "Limit nofile (esync) OK: "+val, "", "")
	} else {
		addIssue("UWAGA", "Linux Core", fmt.Sprintf("Niski limit nofile: %d (zalecane >= 524288).", c.NofileHard), "Zastosuj naprawe systemowa nofile.", "")
	}
	if c.MaxMapCount != nil {
		if *c.MaxMapCount >= 1048576 {
			addIssue("OK", "Linux Core", fmt.Sprintf("vm.max_map_count OK: %d", *c.MaxMapCount), "", "")
		} else {
			addIssue("UWAGA", "Linux Core", fmt.Sprintf("Niskie vm.max_map_count: %d (zalecane 2147483642).", *c.MaxMapCount), "Zastosuj naprawe systemowa vm.max_map_count.", "")
		}
	}
	if len(e.VulkanICDs) > 0 {
		addIssue("OK", "GPU", fmt.Sprintf("Sterowniki Vulkan ICD wykryte: %d", len(e.VulkanICDs)), "", "")
	} else if mode == "flatpak" {
		addIssue("INFO", "GPU", "Flatpak Steam uzywa wlasnego runtime Vulkan.", "", "")
	} else {
		addIssue("UWAGA", "GPU", "Brak plikow Vulkan ICD.", env.VulkanInstallHint(e), "")
	}
	if len(e.DRINodes) == 0 {
		addIssue("UWAGA", "GPU", "Brak wezlow /dev/dri/renderD*.", "", "")
	} else if e.DRIRWOK {
		addIssue("OK", "GPU", "Dostep rw do /dev/dri/renderD* OK.", "", "")
	} else {
		addIssue("BLAD", "GPU", "Brak uprawnien rw do /dev/dri/renderD*.", "Uzyj naprawy systemowej grup video/render.", "")
	}
	if e.SessionType == "wayland" {
		if e.XDGRuntimeDir == "" {
			addIssue("UWAGA", "Wayland", "Brak XDG_RUNTIME_DIR w sesji Wayland.", "", "")
		} else {
			addIssue("OK", "Wayland", fmt.Sprintf("Wayland + XDG_RUNTIME_DIR OK (%s).", e.Desktop), "", "")
		}
		if e.XWaylandPresent {
			addIssue("OK", "Wayland", "XWayland dostepny dla Proton/Wine.", "", "")
		} else {
			addIssue("UWAGA", "Wayland", "Brak XWayland — gry Proton/Wine moga miec problem.", "", "")
		}
	}
	if e.AudioOK {
		addIssue("OK", "Audio", "Serwer dzwieku aktywny: "+e.AudioServer, "", "")
	}
	if c.PolkitAgent != "" {
		addIssue("OK", "Polkit", "Agent uwierzytelniania root aktywny: "+c.PolkitAgent, "", "")
	}
	if e.IsCachyOS {
		hasCachy := false
		for _, t := range e.CustomProtonTools {
			if strings.Contains(strings.ToLower(t), "cachyos") {
				hasCachy = true
				break
			}
		}
		if hasCachy {
			addIssue("OK", "CachyOS", "Wykryto proton-cachyos w compatibilitytools.d.", "", "")
		}
	}
	if rep.SteamworksRedistInstalled {
		addIssue("OK", "Steamworks", "Steamworks Common Redistributables (228980) zainstalowane.", "", "")
	}
	if len(rep.Fixes.OrphanCompatDirs) > 0 {
		addIssue("INFO", "Porzadek", fmt.Sprintf("Znaleziono %d osieroconych prefiksow compatdata (po odinstalowanych grach).", len(rep.Fixes.OrphanCompatDirs)), "Mozesz je bezpiecznie zarchiwizowac (.bak) w panelu Linux Core.", "")
	}

	// Wyniki rownoleglego skanu dozwolonych logow Steam + ~/steam-*.log (bez plikow kont/tokenow!)
	rep.ErrDBStats = errdb.GetStats()
	rep.LogMatches = logMatches
	if len(rep.LogMatches) > 0 {
		errCnt, warnCnt := 0, 0
		for _, m := range rep.LogMatches {
			if m.Severity == "BLAD" {
				errCnt++
			} else if m.Severity == "UWAGA" {
				warnCnt++
			}
		}
		if errCnt > 0 {
			addIssue("UWAGA", "Logi", fmt.Sprintf("Analizator bledow znalazl %d sygnatur (w tym %d BLAD) w logach Steam/Proton.", len(rep.LogMatches), errCnt), "Otworz zakladke 'Diagnoza bledow' lub uruchom kscheck --scan-logs.", "")
		} else if warnCnt > 0 {
			addIssue("INFO", "Logi", fmt.Sprintf("Analizator bledow znalazl %d ostrzezen w logach Steam/Proton.", warnCnt), "Sprawdz szczegoly w zakladce 'Diagnoza bledow'.", "")
		}
	}

	sort.Slice(rep.Games, func(i, j int) bool {
		ord := map[string]int{"BLAD": 0, "UWAGA": 1, "OK": 2}
		if ord[rep.Games[i].Status] != ord[rep.Games[j].Status] {
			return ord[rep.Games[i].Status] < ord[rep.Games[j].Status]
		}
		return strings.ToLower(rep.Games[i].Name) < strings.ToLower(rep.Games[j].Name)
	})

	score := 100 - rep.CntFail*15 - rep.CntWarn*4
	if score < 0 {
		score = 0
	} else if score > 100 {
		score = 100
	}
	rep.HealthScore = score
	switch {
	case rep.CntFail > 0:
		rep.Status = "BLAD"
	case rep.CntWarn > 0:
		rep.Status = "UWAGA"
	default:
		rep.Status = "OK"
	}

	rep.PrivilegedFixes = BuildPrivilegedFixes(&rep)
	rep.CompatProfiles = profiles.Build(&rep)
	rep.ScanDurationMs = time.Since(t0).Milliseconds()
	return rep
}

func DiagnoseMissingExe(rawPath string, rep *types.AuditReport) types.MissingExeReport {
	pStr := strings.Trim(strings.TrimSpace(rawPath), `"'`)
	_, uname, _ := env.CurrentUser()
	res := types.MissingExeReport{
		InputPath: pStr, Findings: []types.ExeFinding{}, AltMatches: []string{}, ExeList: []string{},
	}
	add := func(sev, msg string) { res.Findings = append(res.Findings, types.ExeFinding{Severity: sev, Message: msg}) }
	if pStr == "" {
		add("UWAGA", "Nie podano sciezki do pliku wykonywalnego.")
		return res
	}
	if strings.HasPrefix(pStr, "/home/") {
		rest := strings.TrimPrefix(pStr, "/home/")
		if idx := strings.IndexByte(rest, '/'); idx > 0 {
			pu := rest[:idx]
			if pu != uname {
				add("UWAGA", fmt.Sprintf("Sciezka wskazuje na innego uzytkownika (/home/%s/), aktualny to '%s'.", pu, uname))
			}
		}
	}
	if fi, err := os.Lstat(pStr); err == nil {
		res.Exists = true
		add("OK", "Plik istnieje: "+pStr)
		if fi.Mode()&os.ModeSymlink != 0 {
			if tgt, err := os.Readlink(pStr); err == nil {
				add("INFO", "Symlink -> "+tgt)
			}
		}
		if syscall.Access(pStr, 0x4) == nil {
			add("OK", "Uprawnienie odczytu OK.")
		} else {
			add("BLAD", "Brak uprawnienia odczytu pliku.")
		}
		if !strings.HasSuffix(strings.ToLower(pStr), ".exe") {
			if syscall.Access(pStr, 0x1) == nil {
				add("OK", "Natywny plik ma bit wykonywania (+x).")
			} else {
				add("BLAD", fmt.Sprintf(`Brak bitu +x dla natywnego pliku: chmod +x "%s"`, pStr))
			}
		}
		fst, opts, _, _, _ := env.FSInfo(filepath.Dir(pStr))
		if IsWindowsFS(fst) {
			add("BLAD", "Plik lezy na partycji '"+fst+"'.")
		}
		if strings.Contains(","+opts+",", ",noexec,") {
			add("BLAD", "Partycja ma flage montowania 'noexec'.")
		}
		return res
	}

	add("BLAD", "Plik NIE istnieje: "+pStr)
	if idx := strings.Index(pStr, "/steamapps/common/"); idx != -1 {
		pathLib := pStr[:idx]
		after := pStr[idx+len("/steamapps/common/"):]
		parts := strings.SplitN(after, "/", 2)
		idir := parts[0]
		rel := ""
		if len(parts) == 2 {
			rel = parts[1]
		}
		add("INFO", "Biblioteka ze sciezki: "+pathLib)
		add("INFO", "Folder gry (installdir): "+idir)
		if rel != "" {
			add("INFO", "Szukana sciezka wzgledna: "+rel)
		}

		actualDir := ""
		if st, err := os.Stat(pathLib); err != nil || !st.IsDir() {
			add("BLAD", "Biblioteka nie istnieje lub dysk jest odmontowany: "+pathLib)
		} else {
			fst, opts, _, _, _ := env.FSInfo(pathLib)
			if IsWindowsFS(fst) {
				add("BLAD", "Biblioteka lezy na '"+fst+"' (zalecane ext4/btrfs).")
			}
			if strings.Contains(","+opts+",", ",noexec,") {
				add("BLAD", "Biblioteka zamontowana z flaga 'noexec'.")
			}
			exp := filepath.Join(pathLib, "steamapps", "common", idir)
			if st, err := os.Stat(exp); err == nil && st.IsDir() {
				actualDir = exp
				add("OK", "Folder gry istnieje: "+exp)
			} else if entries, err := os.ReadDir(filepath.Join(pathLib, "steamapps", "common")); err == nil {
				for _, e := range entries {
					if e.IsDir() && strings.EqualFold(e.Name(), idir) {
						actualDir = filepath.Join(pathLib, "steamapps", "common", e.Name())
						res.CaseMismatchPath = actualDir
						add("BLAD", fmt.Sprintf("Roznica wielkosci liter w folderze gry! Jest: '%s', Steam szuka: '%s'", e.Name(), idir))
						break
					}
				}
				if actualDir == "" {
					add("BLAD", "Folder gry nie istnieje: "+exp)
				}
			}
		}

		if rep != nil {
			for _, g := range rep.Games {
				if strings.EqualFold(g.InstallDir, idir) {
					res.MatchedAppID = g.AppID
					res.MatchedName = g.Name
					res.MatchedLib = g.Library
					add("OK", fmt.Sprintf("Dopasowano manifest Steam: '%s' (AppID %s, biblioteka: %s)", g.Name, g.AppID, g.Library))
					if g.StateFlags != "" && g.StateFlags != "4" {
						add("UWAGA", "StateFlags = "+g.StateDesc+" — pobieranie/aktualizacja niezakończona.")
					}
					if g.SizeOnDisk == 0 {
						add("BLAD", "SizeOnDisk = 0 bajtow (sprawdz Proton w Zgodnosci).")
					}
					if g.DownloadingDir != "" {
						add("UWAGA", "Istnieje katalog pobierania: "+g.DownloadingDir)
					}
					exp := filepath.Join(pathLib, "steamapps", "common", idir)
					if g.GamePath != "" && g.GamePath != exp {
						if st, err := os.Stat(g.GamePath); err == nil && st.IsDir() {
							add("UWAGA", "Gra jest w INNEJ bibliotece: "+g.GamePath)
							if actualDir == "" {
								actualDir = g.GamePath
							}
						}
					}
					break
				}
			}
		}

		if actualDir != "" {
			if IsDirEmpty(actualDir) {
				add("BLAD", "Folder gry jest PUSTY! Wymus Proton (Zgodnosc) i zweryfikuj pliki.")
			} else if rel != "" {
				cur := actualDir
				mismatch := false
				for _, seg := range strings.Split(rel, "/") {
					if seg == "" {
						continue
					}
					direct := filepath.Join(cur, seg)
					if _, err := os.Stat(direct); err == nil {
						cur = direct
						continue
					}
					entries, err := os.ReadDir(cur)
					found := ""
					if err == nil {
						for _, e := range entries {
							if strings.EqualFold(e.Name(), seg) {
								found = filepath.Join(cur, e.Name())
								break
							}
						}
					}
					if found != "" {
						mismatch = true
						cur = found
					} else {
						cur = ""
						break
					}
				}
				if mismatch && cur != "" {
					res.CaseMismatchPath = cur
					add("BLAD", "Niezgodnosc wielkosci liter na Linuksie! Znaleziono: "+cur)
				}

				targetLower := strings.ToLower(filepath.Base(rel))
				type item struct {
					p string
					d int
				}
				q := []item{{actualDir, 0}}
				scanned := 0
				for len(q) > 0 && scanned < 3500 {
					c := q[0]
					q = q[1:]
					entries, err := os.ReadDir(c.p)
					if err != nil {
						continue
					}
					for _, e := range entries {
						scanned++
						full := filepath.Join(c.p, e.Name())
						if strings.ToLower(e.Name()) == targetLower && len(res.AltMatches) < 10 {
							res.AltMatches = append(res.AltMatches, full)
						}
						if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".exe") && c.d <= 3 && len(res.ExeList) < 15 {
							res.ExeList = append(res.ExeList, full)
						} else if e.IsDir() && c.d < 5 {
							q = append(q, item{full, c.d + 1})
						}
					}
				}
				if len(res.ExeList) == 0 {
					add("UWAGA", "Nie znaleziono zadnych plikow .exe w folderze gry.")
				}
			}
		}
	} else {
		add("INFO", "Sciezka nie zawiera wzorca '.../steamapps/common/...'.")
		if st, err := os.Stat(filepath.Dir(pStr)); err != nil || !st.IsDir() {
			add("BLAD", "Katalog nadrzedny rowniez nie istnieje: "+filepath.Dir(pStr))
		}
	}
	return res
}
