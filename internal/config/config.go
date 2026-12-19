package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/RedPands2221/kscheck/internal/types"
)

func HomeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	h, _ := os.UserHomeDir()
	return h
}

func ConfigDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, types.AppName)
	}
	return filepath.Join(HomeDir(), ".config", types.AppName)
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.json")
}

func StateDir() string {
	if x := os.Getenv("XDG_STATE_HOME"); x != "" {
		return filepath.Join(x, types.AppName)
	}
	return filepath.Join(HomeDir(), ".local", "state", types.AppName)
}

func DataRoot() string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return x
	}
	return filepath.Join(HomeDir(), ".local", "share")
}

func AppDataDir() string {
	return filepath.Join(DataRoot(), types.AppName)
}

func LocalBinDir() string {
	return filepath.Join(HomeDir(), ".local", "bin")
}

func ValidThemes() []string {
	return []string{"midnight", "aurora", "breeze", "emerald", "amber", "light"}
}

func Default() types.Config {
	return types.Config{
		Version:              types.Version,
		SteamMode:            "auto",
		SteamRoot:            "",
		DefaultAppID:         "",
		PreferredProton:      "",
		NotifyOnIssues:       true,
		AutoCheckUpdates:     true,
		AutoCheckHours:       6,
		LowSpaceWarnGB:       10,
		LowSpaceFailGB:       2,
		SkipAppIDs:           []string{types.DefaultSpacewarSkipID},
		ArchiveLogsDays:      7,
		ShowBenignSteamAppID: false,
		Theme:                "midnight",
	}
}

func Load() types.Config {
	cfg := Default()
	raw, err := os.ReadFile(ConfigPath())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(raw, &cfg)

	themeOK := false
	for _, t := range ValidThemes() {
		if cfg.Theme == t {
			themeOK = true
			break
		}
	}
	if !themeOK {
		cfg.Theme = "midnight"
	}
	if cfg.LowSpaceWarnGB < 1 {
		cfg.LowSpaceWarnGB = 10
	}
	if cfg.LowSpaceFailGB < 1 || cfg.LowSpaceFailGB > cfg.LowSpaceWarnGB {
		cfg.LowSpaceFailGB = 2
	}
	if cfg.AutoCheckHours < 1 {
		cfg.AutoCheckHours = 6
	}
	// Zawsze zachowuj chroniony AppID 480 (Spacewar SDK)
	has480 := false
	clean := make([]string, 0, len(cfg.SkipAppIDs)+1)
	for _, id := range cfg.SkipAppIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		isNum := true
		for _, r := range id {
			if r < '0' || r > '9' {
				isNum = false
				break
			}
		}
		if !isNum {
			continue
		}
		if id == types.DefaultSpacewarSkipID {
			has480 = true
		}
		clean = append(clean, id)
	}
	if !has480 {
		clean = append(clean, types.DefaultSpacewarSkipID)
	}
	cfg.SkipAppIDs = clean
	return cfg
}

func Save(cfg types.Config, dryRun bool) (bool, string) {
	p := ConfigPath()
	if dryRun {
		return true, "[DRY-RUN] Zapisalbym konfiguracje: " + p
	}
	cfg.Version = types.Version
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, "Blad tworzenia katalogu konfiguracji: " + err.Error()
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return false, "Blad serializacji konfiguracji: " + err.Error()
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return false, "Blad zapisu pliku tymczasowego: " + err.Error()
	}
	if err := os.Rename(tmp, p); err != nil {
		return false, "Blad podmiany konfiguracji: " + err.Error()
	}
	return true, "Zapisano konfiguracje: " + p
}
