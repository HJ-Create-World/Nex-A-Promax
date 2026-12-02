package provider

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// KeyStore BYOK 密钥存储接口。M1 迁移到 zalando/go-keyring（OS 凭据库）。
// M0 用 DPAPI 不可用时的降级方案：0600 权限文件 + base64 混淆（明确标注非安全存储）。
// 安全红线（AGENTS.md）：密钥绝不进配置 JSON 明文、绝不进 git。
type KeyStore interface {
	Set(providerID, apiKey string) error
	Get(providerID string) (string, error)
	Delete(providerID string) error
}

// fileKeyStore M0 过渡实现：~/.nex-a-promax/keys.json，权限 0600
type fileKeyStore struct {
	mu   sync.Mutex
	path string
}

func NewFileKeyStore(dataDir string) KeyStore {
	return &fileKeyStore{path: filepath.Join(dataDir, "keys.json")}
}

type keyFile struct {
	Keys map[string]string `json:"keys"`
}

func (f *fileKeyStore) load() (keyFile, error) {
	var kf keyFile
	b, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			kf.Keys = map[string]string{}
			return kf, nil
		}
		return kf, err
	}
	if err := json.Unmarshal(b, &kf); err != nil {
		return kf, fmt.Errorf("keys.json corrupted: %w", err)
	}
	if kf.Keys == nil {
		kf.Keys = map[string]string{}
	}
	return kf, nil
}

func (f *fileKeyStore) save(kf keyFile) error {
	b, err := json.MarshalIndent(kf, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}

func (f *fileKeyStore) Set(providerID, apiKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	kf, err := f.load()
	if err != nil {
		return err
	}
	kf.Keys[providerID] = base64.StdEncoding.EncodeToString([]byte(apiKey))
	return f.save(kf)
}

func (f *fileKeyStore) Get(providerID string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	kf, err := f.load()
	if err != nil {
		return "", err
	}
	v, ok := kf.Keys[providerID]
	if !ok {
		return "", fmt.Errorf("no key for provider: %s", providerID)
	}
	b, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (f *fileKeyStore) Delete(providerID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	kf, err := f.load()
	if err != nil {
		return err
	}
	delete(kf.Keys, providerID)
	return f.save(kf)
}