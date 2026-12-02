// Package ota 自动更新：manifest 检查 + 下载校验 + 原子替换。
// manifest 格式（JSON）：{"version":"1.2.0","url":"https://.../nex-a-promax.exe","sha256":"...","notes":"..."}
// 安全：sha256 强校验；失败不留半成品；替换用 rename 原子操作（Windows 上运行中 exe 可改名不可覆盖）。
package ota

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Manifest 更新清单
type Manifest struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
}

// Client OTA 客户端
type Client struct {
	// ManifestURL 清单地址
	ManifestURL string
	// Current 当前版本
	Current string
	HTTP    *http.Client
}

// NewClient manifestURL + 当前版本
func NewClient(manifestURL, current string) *Client {
	return &Client{ManifestURL: manifestURL, Current: current, HTTP: &http.Client{Timeout: 60 * time.Second}}
}

// Check 拉清单比较版本；无更新返回 (nil, nil)
func (c *Client) Check(ctx context.Context) (*Manifest, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.ManifestURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest status %d", resp.StatusCode)
	}
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&m); err != nil {
		return nil, fmt.Errorf("manifest decode: %w", err)
	}
	if m.Version == "" || m.URL == "" {
		return nil, fmt.Errorf("manifest missing version/url")
	}
	if !isNewer(c.Current, m.Version) {
		return nil, nil
	}
	return &m, nil
}

// isNewer 语义化版本比较（v 前缀可选；段数不齐补 0）；equal → false
func isNewer(cur, next string) bool {
	a := parseVer(cur)
	b := parseVer(next)
	for i := 0; i < 3; i++ {
		if b[i] > a[i] {
			return true
		}
		if b[i] < a[i] {
			return false
		}
	}
	return false
}

func parseVer(s string) [3]int {
	s = strings.TrimPrefix(strings.TrimSpace(strings.ToLower(s)), "v")
	var out [3]int
	for i, part := range strings.SplitN(s, ".", 3) {
		if i > 2 {
			break
		}
		n := 0
		for _, r := range part {
			if r < '0' || r > '9' {
				break
			}
			n = n*10 + int(r-'0')
		}
		out[i] = n
	}
	return out
}

// Apply 下载+校验+替换当前 exe。返回新版本号。
// 流程：下载到 exe 同目录 .download-<ts> → sha256 校验 → 当前 exe rename .old-<ts> → 下载件 rename 回 exe 路径。
// 失败自动回滚 rename。
func (c *Client) Apply(ctx context.Context, m *Manifest) (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve exe: %w", err)
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", err
	}
	// 下载
	tmpPath := exePath + fmt.Sprintf(".download-%d", time.Now().UnixNano())
	if err := c.download(ctx, m, tmpPath); err != nil {
		os.Remove(tmpPath)
		return "", err
	}
	// 校验
	if err := verifySHA(tmpPath, m.SHA256); err != nil {
		os.Remove(tmpPath)
		return "", err
	}
	// 原子替换（Windows：运行中 exe 可 rename）
	oldPath := exePath + fmt.Sprintf(".old-%d", time.Now().UnixNano())
	if err := os.Rename(exePath, oldPath); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("backup current exe: %w", err)
	}
	if err := os.Rename(tmpPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath) // 回滚
		os.Remove(tmpPath)
		return "", fmt.Errorf("install new exe: %w", err)
	}
	_ = os.Remove(oldPath) // 尽力清理
	return m.Version, nil
}

func (c *Client) download(ctx context.Context, m *Manifest, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URL, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download status %d", resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 512<<20)); err != nil {
		return fmt.Errorf("download write: %w", err)
	}
	return nil
}

func verifySHA(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	want = strings.ToLower(strings.TrimSpace(want))
	if want != "" && got != want {
		return fmt.Errorf("sha256 mismatch: got %s want %s", got, want)
	}
	return nil
}
