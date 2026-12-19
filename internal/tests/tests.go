package tests

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/RedPands2221/kscheck/internal/env"
	"github.com/RedPands2221/kscheck/internal/types"
)

func checkTCP(host string, port int, timeout time.Duration) (bool, string) {
	t0 := time.Now()
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), timeout)
	if err != nil {
		return false, err.Error()
	}
	_ = conn.Close()
	return true, fmt.Sprintf("Polaczono (%d ms)", time.Since(t0).Milliseconds())
}

// RunAll uruchamia rownolegle aktywne testy GPU, dyskow, sesji KDE/Wayland, Polkit i Steam.
func RunAll(rep *types.AuditReport) []types.LiveTestResult {
	e := rep.Env
	c := e.Core

	runners := []func() types.LiveTestResult{
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "vulkan", Name: "Test Vulkan (DXVK / VKD3D)"}
			if env.Which("vulkaninfo") {
				rc, out, errOut := env.SafeRun(6*time.Second, "vulkaninfo", "--summary")
				if rc == 0 && strings.TrimSpace(out) != "" {
					var dev, api string
					for _, ln := range strings.Split(out, "\n") {
						if dev == "" && strings.Contains(ln, "deviceName") && strings.Contains(ln, "=") {
							dev = strings.TrimSpace(strings.SplitN(ln, "=", 2)[1])
						} else if api == "" && strings.Contains(ln, "apiVersion") && strings.Contains(ln, "=") {
							api = strings.TrimSpace(strings.SplitN(ln, "=", 2)[1])
						}
					}
					r.Status = "OK"
					if dev != "" {
						r.Summary = dev
						if api != "" {
							r.Summary += " (API " + api + ")"
						}
					} else {
						r.Summary = "Vulkan dziala poprawnie"
					}
					lines := strings.Split(strings.TrimSpace(out), "\n")
					if len(lines) > 16 {
						lines = lines[:16]
					}
					r.Details = strings.Join(lines, "\n")
				} else {
					r.Status = "BLAD"
					r.Summary = "vulkaninfo zwrocil blad"
					r.Details = strings.TrimSpace(errOut + "\n" + out)
				}
			} else if len(e.VulkanICDs) > 0 {
				r.Status = "UWAGA"
				r.Summary = fmt.Sprintf("Wykryto %d ICD, brak vulkaninfo", len(e.VulkanICDs))
				r.Details = env.VulkanInstallHint(e)
			} else {
				r.Status = "BLAD"
				r.Summary = "Brak sterownikow Vulkan ICD"
				r.Details = env.VulkanInstallHint(e)
			}
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "opengl", Name: "Test OpenGL / GLX"}
			if env.Which("glxinfo") {
				rc, out, errOut := env.SafeRun(5*time.Second, "glxinfo", "-B")
				if rc == 0 && strings.TrimSpace(out) != "" {
					var rend, direct string
					for _, ln := range strings.Split(out, "\n") {
						if strings.Contains(ln, "OpenGL renderer string:") {
							rend = strings.TrimSpace(strings.SplitN(ln, ":", 2)[1])
						} else if strings.Contains(ln, "direct rendering:") {
							direct = strings.TrimSpace(strings.SplitN(ln, ":", 2)[1])
						}
					}
					if strings.EqualFold(direct, "yes") || rend != "" {
						r.Status = "OK"
					} else {
						r.Status = "UWAGA"
					}
					if rend != "" {
						r.Summary = rend
					} else {
						r.Summary = "direct rendering: " + direct
					}
					lines := strings.Split(strings.TrimSpace(out), "\n")
					if len(lines) > 14 {
						lines = lines[:14]
					}
					r.Details = strings.Join(lines, "\n")
				} else {
					r.Status = "UWAGA"
					r.Summary = "glxinfo niedostepny (np. czysty Wayland)"
					r.Details = strings.TrimSpace(errOut)
				}
			} else {
				r.Status = "INFO"
				r.Summary = "Brak glxinfo (opcjonalne)"
				r.Details = "Do gier Vulkan/Proton nie jest wymagany."
			}
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "write_probe", Name: "Test zapisu bibliotek Steam"}
			if len(rep.Libraries) == 0 {
				r.Status = "BLAD"
				r.Summary = "Brak bibliotek Steam"
				r.Details = "Nie znaleziono katalogu steamapps."
			} else {
				var lines []string
				anyFail := false
				for _, lib := range rep.Libraries {
					probe := filepath.Join(lib.Path, "steamapps", fmt.Sprintf(".kscheck_write_test_%d", os.Getpid()))
					if err := os.WriteFile(probe, []byte("ok"), 0o644); err != nil {
						anyFail = true
						lines = append(lines, fmt.Sprintf("[BLAD] %s: %s", lib.Path, err.Error()))
					} else {
						_ = os.Remove(probe)
						lines = append(lines, fmt.Sprintf("[OK] %s (%s)", lib.Path, lib.FSType))
					}
				}
				if anyFail {
					r.Status = "BLAD"
					r.Summary = "Blad zapisu w bibliotece Steam"
				} else {
					r.Status = "OK"
					r.Summary = fmt.Sprintf("Wszystkie biblioteki (%d) zapisywalne", len(rep.Libraries))
				}
				r.Details = strings.Join(lines, "\n")
			}
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "gpu_dri", Name: "Uprawnienia GPU (/dev/dri)"}
			if len(e.DRINodes) == 0 {
				r.Status = "UWAGA"
				r.Summary = "Brak /dev/dri/renderD*"
				r.Details = "Sprawdz sterowniki karty graficznej."
			} else if e.DRIRWOK {
				r.Status = "OK"
				r.Summary = fmt.Sprintf("Dostep rw OK (%d wezlow)", len(e.DRINodes))
				r.Details = strings.Join(e.DRINodes, "\n")
			} else {
				r.Status = "BLAD"
				r.Summary = "Brak dostepu rw do renderD*"
				r.Details = "Uzyj naprawy systemowej grup video/render (pkexec/sudo)."
			}
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "session", Name: "KDE / Wayland / Audio / Polkit"}
			audioLbl := "brak"
			if e.AudioOK {
				audioLbl = e.AudioServer
			}
			pkLbl := "brak agenta"
			if c.PolkitAgent != "" {
				pkLbl = c.PolkitAgent
			}
			st := "OK"
			if e.SessionType == "wayland" && (e.XDGRuntimeDir == "" || !e.XWaylandPresent) {
				st = "UWAGA"
			}
			if !e.AudioOK && (e.SessionType == "wayland" || e.SessionType == "x11") {
				st = "UWAGA"
			}
			r.Status = st
			r.Summary = fmt.Sprintf("%s (%s) | Audio: %s", e.Desktop, e.SessionType, audioLbl)
			r.Details = fmt.Sprintf("WAYLAND_DISPLAY=%s  DISPLAY=%s\nXWayland=%v  XDG_RUNTIME_DIR=%s\nPolkit agent=%s",
				e.WaylandDisplay, e.X11Display, e.XWaylandPresent, e.XDGRuntimeDir, pkLbl)
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "linux_core", Name: "Linux Core (limity i scheduler)"}
			okNF := c.NofileUnlimited || c.NofileHard >= 524288
			okMM := c.MaxMapCount == nil || *c.MaxMapCount >= 1048576
			if okNF && okMM {
				r.Status = "OK"
			} else {
				r.Status = "UWAGA"
			}
			mmStr := "?"
			if c.MaxMapCount != nil {
				mmStr = fmt.Sprintf("%d", *c.MaxMapCount)
			}
			r.Summary = fmt.Sprintf("nofile=%d | max_map_count=%s | sched_ext=%s", c.NofileHard, mmStr, orDefault(c.SchedExtState, "brak"))
			slStr := "?"
			if c.SplitLockMitigate != nil {
				slStr = fmt.Sprintf("%d", *c.SplitLockMitigate)
			}
			r.Details = fmt.Sprintf("CPU: %s (%d watkow, gov=%s)\nRAM: %.1f%% uzyte | ZRAM=%v\nsplit_lock_mitigate=%s | fstrim.timer=%s",
				orDefault(c.CPUModel, "?"), c.CPUThreads, orDefault(c.CPUGovernor, "?"),
				c.MemUsedPct, c.ZramActive, slStr, orDefault(c.FstrimTimerActive, "?"))
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "steam_net", Name: "Lacznosc z serwerami Steam"}
			hosts := []string{"store.steampowered.com", "api.steampowered.com"}
			okC := 0
			var lines []string
			for _, h := range hosts {
				ok, msg := checkTCP(h, 443, 2500*time.Millisecond)
				if ok {
					okC++
					lines = append(lines, "[OK] "+h+":443 — "+msg)
				} else {
					lines = append(lines, "[UWAGA] "+h+":443 — "+msg)
				}
			}
			if okC == len(hosts) {
				r.Status = "OK"
			} else {
				r.Status = "UWAGA"
			}
			r.Summary = fmt.Sprintf("Osiagalne: %d/%d endpointow HTTPS", okC, len(hosts))
			r.Details = strings.Join(lines, "\n")
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
		func() types.LiveTestResult {
			t0 := time.Now()
			r := types.LiveTestResult{ID: "clock_tls", Name: "Zegar systemowy i TLS (logowanie Steam)"}
			yr := time.Now().Year()
			if yr < 2025 {
				r.Status = "BLAD"
				r.Summary = fmt.Sprintf("Nieprawidlowy rok systemowy: %d", yr)
				r.Details = "Zly zegar systemowy psuje certyfikaty TLS i logowanie Steam. Wlacz NTP (timedatectl set-ntp true)."
			} else {
				r.Status = "OK"
				r.Summary = "Czas systemowy: " + time.Now().Format("2006-01-02 15:04:05 MST")
				r.Details = "Rok systemowy poprawny dla weryfikacji certyfikatow HTTPS/Steam."
			}
			r.DurationMs = time.Since(t0).Milliseconds()
			return r
		},
	}

	out := make([]types.LiveTestResult, len(runners))
	var wg sync.WaitGroup
	for i, fn := range runners {
		wg.Add(1)
		go func(idx int, f func() types.LiveTestResult) {
			defer wg.Done()
			out[idx] = f()
		}(i, fn)
	}
	wg.Wait()
	return out
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
