package env

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/RedPands2221/kscheck/internal/config"
	"github.com/RedPands2221/kscheck/internal/types"
)

func SafeRun(timeout time.Duration, name string, args ...string) (int, string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return -1, stdout.String(), "timeout"
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), stdout.String(), stderr.String()
		}
		return -1, stdout.String(), err.Error()
	}
	return 0, stdout.String(), stderr.String()
}

func Which(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func CurrentUser() (int, string, string) {
	uid := os.Getuid()
	u, err := user.Current()
	if err != nil {
		return uid, os.Getenv("USER"), os.Getenv("USER")
	}
	uname := u.Username
	gname := uname
	if g, err := user.LookupGroupId(u.Gid); err == nil {
		gname = g.Name
	}
	return uid, uname, gname
}

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readActiveBracket(path string) string {
	raw := readTrim(path)
	if raw == "" {
		return ""
	}
	if i := strings.IndexByte(raw, '['); i >= 0 {
		if j := strings.IndexByte(raw[i+1:], ']'); j >= 0 {
			return raw[i+1 : i+1+j]
		}
	}
	return raw
}

func readInt(path string) *int {
	s := readTrim(path)
	if s == "" {
		return nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &v
}

func readInt64(path string) *int64 {
	s := readTrim(path)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

func FSInfo(path string) (fstype, opts string, total, free uint64, usedPct float64) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err == nil && st.Bsize > 0 {
		bs := uint64(st.Bsize)
		total = st.Blocks * bs
		free = st.Bavail * bs
		used := uint64(0)
		if st.Blocks >= st.Bfree {
			used = (st.Blocks - st.Bfree) * bs
		}
		if total > 0 {
			usedPct = float64(used) / float64(total) * 100.0
			if usedPct < 0 {
				usedPct = 0
			} else if usedPct > 100 {
				usedPct = 100
			}
		}
	}
	if Which("findmnt") {
		rc, out, _ := SafeRun(2*time.Second, "findmnt", "-no", "FSTYPE,OPTIONS", "-T", path)
		if rc == 0 {
			fields := strings.Fields(strings.TrimSpace(out))
			if len(fields) >= 1 {
				fstype = fields[0]
			}
			if len(fields) >= 2 {
				opts = fields[1]
			}
		}
	}
	if fstype == "" && Which("df") {
		rc, out, _ := SafeRun(2*time.Second, "df", "-PT", path)
		if rc == 0 {
			lines := strings.Split(strings.TrimSpace(out), "\n")
			if len(lines) >= 2 {
				cols := strings.Fields(lines[1])
				if len(cols) >= 2 {
					fstype = cols[1]
				}
			}
		}
	}
	return
}

func DetectCustomProtonTools(steamRoot string) []string {
	home := config.HomeDir()
	roots := []string{}
	if steamRoot != "" {
		roots = append(roots, filepath.Join(steamRoot, "compatibilitytools.d"))
	}
	roots = append(roots,
		filepath.Join(home, ".steam", "root", "compatibilitytools.d"),
		filepath.Join(home, ".steam", "compatibilitytools.d"),
		"/usr/share/steam/compatibilitytools.d",
		"/usr/local/share/steam/compatibilitytools.d",
	)
	seenRoots := map[string]bool{}
	seenNames := map[string]bool{}
	out := make([]string, 0, 8)
	for _, r := range roots {
		real, err := filepath.EvalSymlinks(r)
		if err != nil {
			real = r
		}
		if seenRoots[real] {
			continue
		}
		seenRoots[real] = true
		entries, err := os.ReadDir(real)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(r, "/usr/") {
				name += " (system)"
			}
			if !seenNames[name] {
				seenNames[name] = true
				out = append(out, name)
			}
		}
	}
	sort.Strings(out)
	return out
}

func detectVendorName(id string) string {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "0x1002":
		return "AMD"
	case "0x10de":
		return "NVIDIA"
	case "0x8086":
		return "Intel"
	default:
		if id == "" {
			return "nieznany"
		}
		return id
	}
}

func detectGPUs() []types.GPUDevice {
	matches, _ := filepath.Glob("/sys/class/drm/card[0-9]*")
	sort.Strings(matches)
	out := make([]types.GPUDevice, 0, 2)
	for _, m := range matches {
		base := filepath.Base(m)
		if strings.Contains(base, "-") {
			continue
		}
		vendor := detectVendorName(readTrim(filepath.Join(m, "device", "vendor")))
		devID := readTrim(filepath.Join(m, "device", "device"))
		drv := ""
		if link, err := os.Readlink(filepath.Join(m, "device", "driver")); err == nil {
			drv = filepath.Base(link)
		}
		var vram uint64
		if raw := readTrim(filepath.Join(m, "device", "mem_info_vram_total")); raw != "" {
			if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
				vram = v
			}
		}
		out = append(out, types.GPUDevice{Card: base, Vendor: vendor, Driver: drv, DeviceID: devID, VRAMBytes: vram})
	}
	return out
}

func detectCPUInfo() (model string, threads int, governor string, sse42, avx, avx2, avx512 bool) {
	threads = runtime.NumCPU()
	if f, err := os.Open("/proc/cpuinfo"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		gotModel, gotFlags := false, false
		for sc.Scan() {
			ln := sc.Text()
			if !gotModel && strings.HasPrefix(ln, "model name") {
				if parts := strings.SplitN(ln, ":", 2); len(parts) == 2 {
					model = strings.TrimSpace(parts[1])
					gotModel = true
				}
			}
			if !gotFlags && strings.HasPrefix(ln, "flags") {
				if parts := strings.SplitN(ln, ":", 2); len(parts) == 2 {
					flagSet := map[string]bool{}
					for _, fl := range strings.Fields(parts[1]) {
						flagSet[fl] = true
					}
					sse42 = flagSet["sse4_2"]
					avx = flagSet["avx"]
					avx2 = flagSet["avx2"]
					avx512 = flagSet["avx512f"]
					gotFlags = true
				}
			}
			if gotModel && gotFlags {
				break
			}
		}
	}
	governor = readTrim("/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor")
	return
}

func detectMemAndSwap() (memTotal, memAvail uint64, memPct float64, swapTotal, swapFree uint64, zram bool) {
	if f, err := os.Open("/proc/meminfo"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			fields := strings.Fields(sc.Text())
			if len(fields) < 2 {
				continue
			}
			val, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				continue
			}
			bytesVal := val * 1024
			switch fields[0] {
			case "MemTotal:":
				memTotal = bytesVal
			case "MemAvailable:":
				memAvail = bytesVal
			case "SwapTotal:":
				swapTotal = bytesVal
			case "SwapFree:":
				swapFree = bytesVal
			}
		}
	}
	if memTotal > 0 {
		used := uint64(0)
		if memTotal >= memAvail {
			used = memTotal - memAvail
		}
		memPct = float64(used) / float64(memTotal) * 100.0
	}
	swaps := readTrim("/proc/swaps")
	zram = strings.Contains(strings.ToLower(swaps), "zram")
	return
}

func detectUptime() string {
	s := readTrim("/proc/uptime")
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return ""
	}
	d := time.Duration(secs) * time.Second
	days := int(d.Hours()) / 24
	hrs := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hrs, mins)
	}
	if hrs > 0 {
		return fmt.Sprintf("%dh %dm", hrs, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

func detectPolkitAgent() string {
	agents := []string{
		"polkit-kde-authentication-agent-1",
		"hyprpolkitagent",
		"polkit-gnome-authentication-agent-1",
		"lxpolkit",
		"mate-polkit",
		"xfce-polkit",
		"polkit-mate-authentication-agent-1",
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "cmdline"))
		if err != nil || len(b) == 0 {
			continue
		}
		s := string(b)
		for _, a := range agents {
			if strings.Contains(s, a) {
				return a
			}
		}
	}
	return ""
}

func Detect(steamRoot, steamMode string) types.EnvironmentInfo {
	e := types.EnvironmentInfo{
		Arch:              runtime.GOARCH,
		VulkanICDs:        []string{},
		DRINodes:          []string{},
		Tools:             map[string]bool{},
		ProtonLogs:        []types.ProtonLog{},
		CustomProtonTools: DetectCustomProtonTools(steamRoot),
	}

	// /etc/os-release
	e.DistroID = "linux"
	e.DistroName = "Linux"
	if f, err := os.Open("/etc/os-release"); err == nil {
		defer f.Close()
		kv := map[string]string{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			ln := sc.Text()
			if ln == "" || strings.HasPrefix(ln, "#") || !strings.Contains(ln, "=") {
				continue
			}
			parts := strings.SplitN(ln, "=", 2)
			k := strings.TrimSpace(parts[0])
			v := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
			kv[k] = v
		}
		if id := strings.ToLower(kv["ID"]); id != "" {
			e.DistroID = id
		}
		if pn := kv["PRETTY_NAME"]; pn != "" {
			e.DistroName = pn
		} else if n := kv["NAME"]; n != "" {
			e.DistroName = n
		}
		idLike := strings.ToLower(kv["ID_LIKE"])
		e.IsCachyOS = strings.Contains(e.DistroID, "cachyos") || strings.Contains(strings.ToLower(e.DistroName), "cachyos")
		e.IsArchFamily = e.IsCachyOS ||
			e.DistroID == "arch" || e.DistroID == "endeavouros" ||
			e.DistroID == "manjaro" || e.DistroID == "garuda" ||
			e.DistroID == "steamos" || e.DistroID == "artix" ||
			strings.Contains(idLike, "arch")
	}

	// Kernel release
	var uts syscall.Utsname
	if err := syscall.Uname(&uts); err == nil {
		b := make([]byte, 0, len(uts.Release))
		for _, c := range uts.Release {
			if c == 0 {
				break
			}
			b = append(b, byte(c))
		}
		e.Kernel = string(b)
	}

	// Desktop / Wayland / X11
	e.Desktop = os.Getenv("XDG_CURRENT_DESKTOP")
	if e.Desktop == "" {
		e.Desktop = os.Getenv("DESKTOP_SESSION")
	}
	if e.Desktop == "" {
		e.Desktop = "nieznane"
	}
	ld := strings.ToLower(e.Desktop)
	e.IsKDE = strings.Contains(ld, "kde") || strings.Contains(ld, "plasma") ||
		strings.EqualFold(os.Getenv("KDE_FULL_SESSION"), "true") || os.Getenv("KDE_SESSION_VERSION") != ""
	e.WaylandDisplay = os.Getenv("WAYLAND_DISPLAY")
	e.X11Display = os.Getenv("DISPLAY")
	st := strings.ToLower(os.Getenv("XDG_SESSION_TYPE"))
	switch st {
	case "wayland", "x11", "tty", "mir":
		e.SessionType = st
	default:
		if e.WaylandDisplay != "" {
			e.SessionType = "wayland"
		} else if e.X11Display != "" {
			e.SessionType = "x11"
		} else {
			e.SessionType = "tty"
		}
	}
	e.XWaylandPresent = Which("Xwayland") || (e.SessionType == "wayland" && e.X11Display != "")
	e.XDGRuntimeDir = os.Getenv("XDG_RUNTIME_DIR")

	// Audio
	if e.XDGRuntimeDir != "" {
		if _, err := os.Stat(filepath.Join(e.XDGRuntimeDir, "pipewire-0")); err == nil {
			e.AudioOK = true
			e.AudioServer = "PipeWire"
		} else if _, err := os.Stat(filepath.Join(e.XDGRuntimeDir, "pulse", "native")); err == nil {
			e.AudioOK = true
			e.AudioServer = "PulseAudio"
		}
	}

	// Package manager
	for _, pm := range []string{"pacman", "dnf", "apt-get", "zypper", "nix"} {
		if Which(pm) {
			if pm == "apt-get" {
				e.PkgManager = "apt"
			} else {
				e.PkgManager = pm
			}
			break
		}
	}

	// HOME disk
	home := config.HomeDir()
	e.HomeFSType, e.HomeMountOpts, e.HomeTotalBytes, e.HomeFreeBytes, e.HomeUsedPct = FSInfo(home)

	// Vulkan ICDs
	for _, d := range []string{
		"/usr/share/vulkan/icd.d",
		"/etc/vulkan/icd.d",
		filepath.Join(home, ".local", "share", "vulkan", "icd.d"),
	} {
		files, _ := filepath.Glob(filepath.Join(d, "*.json"))
		sort.Strings(files)
		e.VulkanICDs = append(e.VulkanICDs, files...)
	}

	// /dev/dri/renderD*
	nodes, _ := filepath.Glob("/dev/dri/renderD*")
	sort.Strings(nodes)
	e.DRINodes = nodes
	for _, n := range nodes {
		if syscall.Access(n, 0x6) == nil { // R_OK|W_OK
			e.DRIRWOK = true
			break
		}
	}

	// Tools
	for _, t := range []string{
		"vulkaninfo", "glxinfo", "gamemoderun", "mangohud", "gamescope",
		"notify-send", "kdialog", "systemctl", "game-performance",
		"flatpak", "pkexec", "sudo", "journalctl", "scx_lavd", "scx_bpfland",
	} {
		e.Tools[t] = Which(t)
	}

	uid := os.Getuid()
	if e.Tools["systemctl"] {
		if _, err := os.Stat(fmt.Sprintf("/run/user/%d/systemd/private", uid)); err == nil {
			e.SystemdUserOK = true
		}
	}

	// PROTON_LOG=1 logs
	logs, _ := filepath.Glob(filepath.Join(home, "steam-*.log"))
	sort.Strings(logs)
	now := time.Now()
	for _, lp := range logs {
		st, err := os.Stat(lp)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		ageDays := int(now.Sub(st.ModTime()).Hours() / 24)
		if ageDays < 0 {
			ageDays = 0
		}
		e.ProtonLogs = append(e.ProtonLogs, types.ProtonLog{
			Path:    lp,
			Name:    filepath.Base(lp),
			Size:    st.Size(),
			MTime:   st.ModTime().Format("2006-01-02 15:04"),
			AgeDays: ageDays,
		})
	}

	// Linux Core Info
	cpuModel, cpuThreads, cpuGov, hasSSE42, hasAVX, hasAVX2, hasAVX512 := detectCPUInfo()
	memT, memA, memPct, swapT, swapF, zram := detectMemAndSwap()
	core := types.CoreInfo{
		CPUModel:          cpuModel,
		CPUThreads:        cpuThreads,
		CPUGovernor:       cpuGov,
		HasSSE42:          hasSSE42,
		HasAVX:            hasAVX,
		HasAVX2:           hasAVX2,
		HasAVX512:         hasAVX512,
		SchedExtState:     readTrim("/sys/kernel/sched_ext/state"),
		SchedExtOps:       readTrim("/sys/kernel/sched_ext/root/ops"),
		MemTotalBytes:     memT,
		MemAvailBytes:     memA,
		MemUsedPct:        memPct,
		SwapTotalBytes:    swapT,
		SwapFreeBytes:     swapF,
		ZramActive:        zram,
		Swappiness:        readInt("/proc/sys/vm/swappiness"),
		VFSCachePressure:  readInt("/proc/sys/vm/vfs_cache_pressure"),
		MaxMapCount:       readInt64("/proc/sys/vm/max_map_count"),
		SplitLockMitigate: readInt("/proc/sys/kernel/split_lock_mitigate"),
		InotifyMaxWatches:   readInt64("/proc/sys/fs/inotify/max_user_watches"),
		FileMax:             readInt64("/proc/sys/fs/file-max"),
		UsernsClone:         readInt("/proc/sys/kernel/unprivileged_userns_clone"),
		TransparentHugepage: readActiveBracket("/sys/kernel/mm/transparent_hugepage/enabled"),
		NvidiaModeset:       readTrim("/sys/module/nvidia_drm/parameters/modeset"),
		PolkitAgent:       detectPolkitAgent(),
		GPUs:              detectGPUs(),
		UptimeHuman:       detectUptime(),
	}
	cmdline := readTrim("/proc/cmdline")
	if len(cmdline) > 160 {
		cmdline = cmdline[:157] + "..."
	}
	core.KernelCmdlineShort = cmdline

	var rl syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rl); err == nil {
		core.NofileSoft = rl.Cur
		core.NofileHard = rl.Max
		if rl.Max == ^uint64(0) {
			core.NofileUnlimited = true
		}
	}

	if e.Tools["systemctl"] {
		rc, out, _ := SafeRun(2*time.Second, "systemctl", "is-enabled", "fstrim.timer")
		if rc == 0 || strings.TrimSpace(out) != "" {
			core.FstrimTimerActive = strings.TrimSpace(out)
		}
	}
	e.Core = core
	return e
}

func VulkanInstallHint(e types.EnvironmentInfo) string {
	switch {
	case e.IsArchFamily || e.PkgManager == "pacman":
		return "sudo pacman -S vulkan-icd-loader lib32-vulkan-icd-loader vulkan-tools"
	case e.PkgManager == "dnf":
		return "sudo dnf install vulkan-loader vulkan-tools mesa-vulkan-drivers"
	case e.PkgManager == "apt":
		return "sudo apt install libvulkan1 mesa-vulkan-drivers vulkan-tools"
	case e.PkgManager == "zypper":
		return "sudo zypper install libvulkan1 vulkan-tools"
	default:
		return "Zainstaluj sterowniki Vulkan (vulkan-icd-loader / mesa-vulkan-drivers / sterownik NVIDIA)."
	}
}

func KernelErrorsTail(maxLines int) (bool, string) {
	if !Which("journalctl") {
		return false, "Brak narzedzia journalctl w systemie."
	}
	rc, out, err := SafeRun(4*time.Second, "journalctl", "-k", "-b", "-p", "err..emerg", "--no-pager", "-n", strconv.Itoa(maxLines))
	if rc == 0 {
		txt := strings.TrimSpace(out)
		if txt == "" {
			return true, "Brak bledow jadra/GPU w biezacej sesji (journalctl -k -b -p err..emerg)."
		}
		return true, txt
	}
	return false, "Nie mozna odczytac logow jadra bez uprawnien (grupa systemd-journal lub pkexec): " + strings.TrimSpace(err)
}
