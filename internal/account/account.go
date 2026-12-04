package account

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/crypto/scrypt"
)

// User 本地账号（纯本地多用户 profile，无服务器依赖）。
type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	DisplayName  string    `json:"displayName"`
	Role         string    `json:"role"` // admin | member
	Salt         string    `json:"salt"` // hex
	Hash         string    `json:"hash"` // hex scrypt(N=32768,r=8,p=1,32)
	CreatedAt    time.Time `json:"createdAt"`
	LastLoginAt  time.Time `json:"lastLoginAt"`
	Disabled     bool      `json:"disabled"`
}

var (
	ErrUserExists    = errors.New("account: user already exists")
	ErrUserNotFound  = errors.New("account: user not found")
	ErrBadCredentials = errors.New("account: invalid username or password")
	ErrDisabled      = errors.New("account: user disabled")
	ErrWeakPassword  = errors.New("account: password too short (min 6)")
	ErrNameRequired  = errors.New("account: username required")
)

// Store accounts.json 持久化（filepath 目录）。
type Store struct {
	mu   sync.RWMutex
	path string
}

func NewStore(dataDir string) *Store { return &Store{path: filepath.Join(dataDir, "accounts.json")} }

func (s *Store) load() ([]User, error) {
	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) { return nil, nil }
		return nil, err
	}
	var out []User
	if err := json.Unmarshal(b, &out); err != nil { return nil, err }
	return out, nil
}

func (s *Store) save(users []User) error {
	b, err := json.MarshalIndent(users, "", "  ")
	if err != nil { return err }
	return os.WriteFile(s.path, b, 0o600)
}

func hashPassword(password, saltHex string) (string, error) {
	salt, err := hexDecode(saltHex)
	if err != nil { return "", err }
	key, err := scrypt.Key([]byte(password), salt, 32768, 8, 1, 32)
	if err != nil { return "", err }
	return hexEncode(key), nil
}
