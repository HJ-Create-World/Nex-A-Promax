package provider

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/zalando/go-keyring"
)

// KeyStore BYOK 密钥存储接口。M1 迁移到 zalando/go-keyring（OS 凭据库）。
// M0 用 DPAPI 不可用时的降级方案：0600 权限文件 + base64 混淆（明确标注非安全存储）。
// 安全红线（AGENTS.md）：密钥绝不进配置 JSON 明文、绝不进 git。
type KeyStore interface {
	Set(providerID, apiKey string) error
	Get(providerID string) (string, error)
	Delete(providerID string) error
}

// osKeyStore M1 实现：OS 凭据库（Windows Credential Manager / macOS Keychain / Linux Secret Service）
// service 固定 "nex-a-promax"，account = providerID。M0 keys.json 自动迁移（迁完删除明文文件）。
type osKeyStore struct {
	mu      sync.Mutex
	service string
	legacy  string // 旧 keys.json 路径，迁移用
}

func NewFileKeyStore(dataDir string) KeyStore {
	return &osKeyStore{service: "nex-a-promax", legacy: filepath.Join(dataDir, "keys.json")}
}

// migrateLegacy 把 M0 file keyring 迁到 OS 凭据库，成功后删除明文 keys.json
func (k *osKeyStore) migrateLegacy() {
	b, err := os.ReadFile(k.legacy)
	if err != nil {
		return // 没有旧文件，无事
	}
	var kf keyFile
	if err := json.Unmarshal(b, &kf); err != nil || kf.Keys == nil {
		return
	}
	moved := 0
	for pid, v := range kf.Keys {
		if _, err := keyring.Get(k.service, pid); err == nil {
			continue // 已有，跳过
		}
		dec, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			continue
		}
		if err := keyring.Set(k.service, pid, string(dec)); err == nil {
			moved++
		}
	}
	if moved == len(kf.Keys) {
		_ = os.Remove(k.legacy) // 全部迁走才删明文
	}
}

type keyFile struct {
	Keys map[string]string `json:"keys"`
}



func (k *osKeyStore) Set(providerID, apiKey string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.migrateLegacy()
	return keyring.Set(k.service, providerID, apiKey)
}

func (k *osKeyStore) Get(providerID string) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.migrateLegacy()
	v, err := keyring.Get(k.service, providerID)
	if err != nil || v == "" {
		// ErrNotFound 或空值统一视为"未配置"（含 keyring 不可用的兜底场景）
		if err == keyring.ErrNotFound || err == keyring.ErrSetDataTooBig {
			return "", fmt.Errorf("no key for provider: %s", providerID)
		}
		if err != nil && !errors.Is(err, keyring.ErrNotFound) {
			return "", err
		}
		return "", fmt.Errorf("no key for provider: %s", providerID)
	}
	return v, nil
}

func (k *osKeyStore) Delete(providerID string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.migrateLegacy()
	err := keyring.Delete(k.service, providerID)
	if err != nil && errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}