package ota

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestIsNewer(t *testing.T) {
	cases := []struct{ cur, next string; want bool }{
		{"0.1.0", "0.2.0", true},
		{"v1.2.3", "1.3.0", true},
		{"1.0", "1.0.1", true},
		{"1.0.0", "1.0.0", false},
		{"2.0.0", "1.9.9", false},
		{"1.0.0", "2.0", true},
	}
	for _, c := range cases {
		if got := isNewer(c.cur, c.next); got != c.want {
			t.Errorf("isNewer(%s,%s)=%v want %v", c.cur, c.next, got, c.want)
		}
	}
}

func TestCheckNoUpdate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"0.1.0","url":"http://x/exe","sha256":"aa"}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "0.1.0")
	m, err := c.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if m != nil {
		t.Fatalf("want nil (same version), got %+v", m)
	}
}

func TestCheckAndUpdate(t *testing.T) {
	newExe := []byte("NEW-BINARY-CONTENT")
	sum := sha256.Sum256(newExe)
	shaHex := hex.EncodeToString(sum[:])
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			_, _ = w.Write([]byte(`{"version":"0.2.0","url":"` + srv.URL + `/nex.exe","sha256":"` + shaHex + `"}`))
		case "/nex.exe":
			_, _ = w.Write(newExe)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/manifest.json", "0.1.0")
	m, err := c.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if m == nil || m.Version != "0.2.0" {
		t.Fatalf("manifest: %+v", m)
	}

	dir := t.TempDir()
	tmp := filepath.Join(dir, "dl.bin")
	if err := os.WriteFile(tmp, newExe, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifySHA(tmp, shaHex); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := verifySHA(tmp, "deadbeef"); err == nil {
		t.Fatal("want mismatch error")
	}
	if err := verifySHA(tmp, ""); err != nil {
		t.Fatalf("empty sha: %v", err)
	}
}

func TestCheckBadManifest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":""}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "0.1.0")
	if _, err := c.Check(context.Background()); err == nil {
		t.Fatal("want error for missing fields")
	}
}
// TestTokenAuth 私有仓库场景：无 token 401，带 token 放行（manifest 与下载都带 Authorization）
func TestTokenAuth(t *testing.T) {
	newExe := []byte("PRIVATE-BINARY")
	sum := sha256.Sum256(newExe)
	shaHex := hex.EncodeToString(sum[:])
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk-test" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/m.json":
			_, _ = w.Write([]byte(`{"version":"0.2.0","url":"` + srv.URL + `/nex.exe","sha256":"` + shaHex + `"}`))
		case "/nex.exe":
			_, _ = w.Write(newExe)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL+"/m.json", "0.1.0")
	c.Token = "sk-test"
	m, err := c.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if m == nil || m.Version != "0.2.0" {
		t.Fatalf("want manifest 0.2.0, got %+v", m)
	}
	if _, err := c.Apply(context.Background(), m); err != nil {
		t.Fatal(err)
	}
}
