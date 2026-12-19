package updater

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/RedPands2221/kscheck/internal/config"
	"github.com/RedPands2221/kscheck/internal/types"
)

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type ghRelease struct {
	TagName string    `json:"tag_name"`
	HTMLURL string    `json:"html_url"`
	Body    string    `json:"body"`
	Assets  []ghAsset `json:"assets"`
}

func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx != -1 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		out[i], _ = strconv.Atoi(parts[i])
	}
	return out
}

func IsNewer(latest, current string) bool {
	l := parseSemver(latest)
	c := parseSemver(current)
	for i := 0; i < 3; i++ {
		if l[i] > c[i] {
			return true
		}
		if l[i] < c[i] {
			return false
		}
	}
	return false
}

func httpClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

func Check() types.UpdateInfo {
	info := types.UpdateInfo{
		CurrentVersion: types.Version,
		AssetName:      fmt.Sprintf("kscheck-linux-%s", runtime.GOARCH),
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", types.RepoOwner, types.RepoName)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	req.Header.Set("User-Agent", "kscheck/"+types.Version)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := httpClient(8 * time.Second).Do(req)
	if err != nil {
		info.Error = "Brak polaczenia z GitHub: " + err.Error()
		return info
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		info.Error = "Brak opublikowanych wydan (GitHub Releases)."
		return info
	}
	if resp.StatusCode != 200 {
		info.Error = fmt.Sprintf("GitHub API zwrocil HTTP %d", resp.StatusCode)
		return info
	}

	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		info.Error = "Blad odczytu odpowiedzi GitHub: " + err.Error()
		return info
	}
	info.LatestVersion = strings.TrimPrefix(rel.TagName, "v")
	info.ReleaseURL = rel.HTMLURL
	info.ReleaseNotes = strings.TrimSpace(rel.Body)
	if len(info.ReleaseNotes) > 900 {
		info.ReleaseNotes = info.ReleaseNotes[:897] + "..."
	}
	info.UpdateAvailable = IsNewer(rel.TagName, types.Version)

	for _, a := range rel.Assets {
		switch a.Name {
		case info.AssetName:
			info.AssetURL = a.BrowserDownloadURL
		case "kscheck-ui.tar.gz":
			info.UIAssetURL = a.BrowserDownloadURL
		case "SHA256SUMS":
			info.ChecksumsURL = a.BrowserDownloadURL
		}
	}
	return info
}

func downloadFile(url, dst string) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "kscheck/"+types.Version)
	resp, err := httpClient(90 * time.Second).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d dla %s", resp.StatusCode, url)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func parseChecksums(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sums := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 {
			name := strings.TrimPrefix(fields[1], "*")
			sums[name] = strings.ToLower(fields[0])
		}
	}
	return sums, sc.Err()
}

func extractUIBundle(tarGzPath, destDir string) error {
	f, err := os.Open(tarGzPath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	cleanDest := filepath.Clean(destDir)
	if err := os.MkdirAll(cleanDest, 0o755); err != nil {
		return err
	}

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		rel := filepath.Clean(hdr.Name)
		if rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			return fmt.Errorf("niebezpieczna sciezka w archiwum: %s", hdr.Name)
		}
		target := filepath.Join(cleanDest, rel)
		if !strings.HasPrefix(target, cleanDest+string(os.PathSeparator)) && target != cleanDest {
			return fmt.Errorf("wyjscie poza katalog docelowy: %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(0o644)
			if hdr.Mode&0o111 != 0 {
				mode = 0o755
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				_ = out.Close()
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
		}
	}
	return nil
}

// Apply sprawdza dostepnosc aktualizacji, weryfikuje SHA-256 i podmienia binarke + UI atomowo.
func Apply(dryRun, force bool) []types.ActionResult {
	info := Check()
	if info.Error != "" {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: info.Error}}
	}
	if !info.UpdateAvailable && !force {
		return []types.ActionResult{{OK: true, Level: "OK", Message: fmt.Sprintf("Masz juz najnowsza wersje: v%s", types.Version)}}
	}
	if info.AssetURL == "" || info.ChecksumsURL == "" {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: fmt.Sprintf("Wydanie v%s nie zawiera pliku %s lub SHA256SUMS.", info.LatestVersion, info.AssetName)}}
	}

	exePath, err := os.Executable()
	if err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Nie mozna ustalic sciezki binarki: " + err.Error()}}
	}
	if real, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = real
	}

	if dryRun {
		return []types.ActionResult{
			{OK: true, Level: "OK", Message: fmt.Sprintf("[DRY-RUN] Zaktualizowalbym kscheck v%s -> v%s", types.Version, info.LatestVersion)},
			{OK: true, Level: "INFO", Message: "[DRY-RUN] Docelowa binarka: " + exePath},
		}
	}

	tmpDir, err := os.MkdirTemp("", "kscheck-update-*")
	if err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: err.Error()}}
	}
	defer os.RemoveAll(tmpDir)

	sumsPath := filepath.Join(tmpDir, "SHA256SUMS")
	binTmp := filepath.Join(tmpDir, info.AssetName)
	if err := downloadFile(info.ChecksumsURL, sumsPath); err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Blad pobierania SHA256SUMS: " + err.Error()}}
	}
	sums, err := parseChecksums(sumsPath)
	if err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Blad parsowania SHA256SUMS: " + err.Error()}}
	}
	expectedBin, ok := sums[info.AssetName]
	if !ok {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Brak sumy SHA-256 dla " + info.AssetName}}
	}

	if err := downloadFile(info.AssetURL, binTmp); err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Blad pobierania nowej binarki: " + err.Error()}}
	}
	actualBin, err := sha256File(binTmp)
	if err != nil || actualBin != expectedBin {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Weryfikacja SHA-256 binarki nie powiodla sie — przerwano aktualizacje."}}
	}

	results := []types.ActionResult{
		{OK: true, Level: "OK", Message: fmt.Sprintf("SHA-256 OK (%s)", actualBin[:12])},
	}

	// Atomowa podmiana binarki (w tym samym katalogu + kopia .prev)
	targetDir := filepath.Dir(exePath)
	staged := filepath.Join(targetDir, ".kscheck_new_"+strconv.FormatInt(time.Now().Unix(), 10))
	in, err := os.Open(binTmp)
	if err != nil {
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: err.Error()}}
	}
	out, err := os.OpenFile(staged, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		_ = in.Close()
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Brak uprawnien zapisu do " + targetDir + ": " + err.Error()}}
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = in.Close()
		_ = out.Close()
		_ = os.Remove(staged)
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: err.Error()}}
	}
	_ = in.Close()
	if err := out.Close(); err != nil {
		_ = os.Remove(staged)
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: err.Error()}}
	}

	prevBak := exePath + ".prev"
	if err := copyFile(exePath, prevBak, 0o755); err == nil {
		results = append(results, types.ActionResult{OK: true, Level: "INFO", Message: "Kopia poprzedniej wersji: " + prevBak})
	}
	if err := os.Rename(staged, exePath); err != nil {
		_ = os.Remove(staged)
		return []types.ActionResult{{OK: false, Level: "BLAD", Message: "Blad podmiany binarki: " + err.Error()}}
	}
	results = append(results, types.ActionResult{OK: true, Level: "OK", Message: fmt.Sprintf("Zaktualizowano binarke do v%s", info.LatestVersion)})

	// Opcjonalna aktualizacja pakietu UI (kscheck-ui.tar.gz)
	if info.UIAssetURL != "" {
		if expectedUI, ok := sums["kscheck-ui.tar.gz"]; ok {
			uiTmp := filepath.Join(tmpDir, "kscheck-ui.tar.gz")
			if err := downloadFile(info.UIAssetURL, uiTmp); err == nil {
				if actualUI, err := sha256File(uiTmp); err == nil && actualUI == expectedUI {
					if err := extractUIBundle(uiTmp, config.AppDataDir()); err == nil {
						results = append(results, types.ActionResult{OK: true, Level: "OK", Message: "Zaktualizowano interfejs Qt6/QML (kscheck-ui)."})
					} else {
						results = append(results, types.ActionResult{OK: false, Level: "UWAGA", Message: "Blad rozpakowania UI: " + err.Error()})
					}
				} else {
					results = append(results, types.ActionResult{OK: false, Level: "BLAD", Message: "SHA-256 pakietu UI niezgodny — pominieto."})
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				results = append(results, types.ActionResult{OK: false, Level: "UWAGA", Message: "Nie pobrano pakietu UI: " + err.Error()})
			}
		}
	}
	return results
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
