package errdb

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/RedPands2221/kscheck/internal/config"
	"github.com/RedPands2221/kscheck/internal/types"
)

const maxTailBytes = 512 * 1024

var allowedSteamLogs = []string{
	"content_log.txt",
	"compat_log.txt",
	"console_log.txt",
	"shader_log.txt",
	"gameprocess_log.txt",
	"bootstrap_log.txt",
	"stderr.txt",
}

func readTailText(path string, maxBytes int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return ""
	}
	size := st.Size()
	if size == 0 {
		return ""
	}
	if size > maxBytes {
		_, _ = f.Seek(size-maxBytes, io.SeekStart)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return ""
	}
	return string(b)
}

// ScanSystemLogs skanuje wylacznie dozwolone logi Steam oraz ~/steam-*.log (bez plikow kont/tokenow!).
func ScanSystemLogs(steamRoot string) []types.ErrMatch {
	var paths []string
	if steamRoot != "" {
		logsDir := filepath.Join(steamRoot, "logs")
		for _, name := range allowedSteamLogs {
			p := filepath.Join(logsDir, name)
			if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
				paths = append(paths, p)
			}
		}
	}
	pLogs, _ := filepath.Glob(filepath.Join(config.HomeDir(), "steam-*.log"))
	sort.Strings(pLogs)
	paths = append(paths, pLogs...)

	if len(paths) == 0 {
		return []types.ErrMatch{}
	}

	results := make([][]types.ErrMatch, len(paths))
	var wg sync.WaitGroup
	for i, p := range paths {
		wg.Add(1)
		go func(idx int, fp string) {
			defer wg.Done()
			txt := readTailText(fp, maxTailBytes)
			if txt == "" {
				return
			}
			results[idx] = AnalyzeText(txt, filepath.Base(fp))
		}(i, p)
	}
	wg.Wait()

	agg := map[string]*types.ErrMatch{}
	var order []string
	for _, list := range results {
		for _, m := range list {
			key := m.RuleID + "|" + m.AppID
			if ex, ok := agg[key]; ok {
				ex.Count += m.Count
			} else {
				cp := m
				agg[key] = &cp
				order = append(order, key)
			}
		}
	}
	out := make([]types.ErrMatch, 0, len(order))
	for _, k := range order {
		out = append(out, *agg[k])
	}
	sort.Slice(out, func(i, j int) bool {
		ord := map[string]int{"BLAD": 0, "UWAGA": 1, "INFO": 2}
		if ord[out[i].Severity] != ord[out[j].Severity] {
			return ord[out[i].Severity] < ord[out[j].Severity]
		}
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Title < out[j].Title
	})
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}
