package account

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

func hexEncode(b []byte) string { return hex.EncodeToString(b) }

func hexDecode(s string) ([]byte, error) { return hex.DecodeString(strings.TrimSpace(s)) }

func newSalt() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil { return "", err }
	return hexEncode(b), nil
}

func newID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil { return "", err }
	return hexEncode(b), nil
}

// Count 返回账号数（0 = 未初始化，首个注册即管理员）。
func (s *Store) Count() (int, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	users, err := s.load()
	if err != nil { return 0, err }
	return len(users), nil
}

// List 账号清单（管理员视角，脱敏：无 hash/salt）。
func (s *Store) List() ([]User, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	users, err := s.load()
	if err != nil { return nil, err }
	out := make([]User, 0, len(users))
	for _, u := range users {
		u.Salt, u.Hash = "", ""
		out = append(out, u)
	}
	return out, nil
}

// Register 注册；首个用户自动 admin，其余 member。
func (s *Store) Register(name, displayName, password string) (*User, error) {
	name = strings.TrimSpace(name)
	if name == "" { return nil, ErrNameRequired }
	if len(password) < 6 { return nil, ErrWeakPassword }
	s.mu.Lock(); defer s.mu.Unlock()
	users, err := s.load()
	if err != nil { return nil, err }
	for _, u := range users {
		if strings.EqualFold(u.Name, name) { return nil, ErrUserExists }
	}
	salt, err := newSalt()
	if err != nil { return nil, err }
	hash, err := hashPassword(password, salt)
	if err != nil { return nil, err }
	id, err := newID()
	if err != nil { return nil, err }
	role := "member"
	if len(users) == 0 { role = "admin" }
	u := User{ID: id, Name: name, DisplayName: displayName, Role: role, Salt: salt, Hash: hash, CreatedAt: time.Now()}
	users = append(users, u)
	if err := s.save(users); err != nil { return nil, err }
	u.Salt, u.Hash = "", ""
	return &u, nil
}

// Login 校验凭据；成功更新 LastLoginAt。
func (s *Store) Login(name, password string) (*User, error) {
	s.mu.Lock(); defer s.mu.Unlock()
	users, err := s.load()
	if err != nil { return nil, err }
	var found *User
	for i := range users {
		if strings.EqualFold(users[i].Name, strings.TrimSpace(name)) { found = &users[i]; break }
	}
	if found == nil { return nil, ErrBadCredentials }
	if found.Disabled { return nil, ErrDisabled }
	hash, err := hashPassword(password, found.Salt)
	if err != nil { return nil, err }
	if hash != found.Hash { return nil, ErrBadCredentials }
	found.LastLoginAt = time.Now()
	users2 := make([]User, len(users))
	copy(users2, users)
	if err := s.save(users2); err != nil { return nil, err }
	out := *found
	out.Salt, out.Hash = "", ""
	return &out, nil
}

// SetDisabled 启停账号（管理员操作）。
func (s *Store) SetDisabled(id string, disabled bool) error {
	s.mu.Lock(); defer s.mu.Unlock()
	users, err := s.load()
	if err != nil { return err }
	for i := range users {
		if users[i].ID == id {
			users[i].Disabled = disabled
			return s.save(users)
		}
	}
	return ErrUserNotFound
}

// ChangePassword 用户自助改密：校验旧密码 → 新 salt+hash。
func (s *Store) ChangePassword(id, oldPw, newPw string) error {
	if len(newPw) < 6 { return ErrWeakPassword }
	s.mu.Lock(); defer s.mu.Unlock()
	users, err := s.load()
	if err != nil { return err }
	for i := range users {
		if users[i].ID == id {
			if users[i].Disabled { return ErrDisabled }
			hash, err := hashPassword(oldPw, users[i].Salt)
			if err != nil { return err }
			if hash != users[i].Hash { return ErrBadCredentials }
			salt, err := newSalt()
			if err != nil { return err }
			newHash, err := hashPassword(newPw, salt)
			if err != nil { return err }
			users[i].Salt, users[i].Hash = salt, newHash
			return s.save(users)
		}
	}
	return ErrUserNotFound
}

// ResetPassword 管理员重置任意账号密码（不需要旧密码）。
func (s *Store) ResetPassword(id, newPw string) error {
	if len(newPw) < 6 { return ErrWeakPassword }
	s.mu.Lock(); defer s.mu.Unlock()
	users, err := s.load()
	if err != nil { return err }
	for i := range users {
		if users[i].ID == id {
			salt, err := newSalt()
			if err != nil { return err }
			newHash, err := hashPassword(newPw, salt)
			if err != nil { return err }
			users[i].Salt, users[i].Hash = salt, newHash
			return s.save(users)
		}
	}
	return ErrUserNotFound
}

// Delete 删除账号（管理员操作；不能删除自己/最后一个 admin——由调用方校验 ID 归属）。
func (s *Store) Delete(id string) error {
	s.mu.Lock(); defer s.mu.Unlock()
	users, err := s.load()
	if err != nil { return err }
	for i := range users {
		if users[i].ID == id {
			users = append(users[:i], users[i+1:]...)
			return s.save(users)
		}
	}
	return ErrUserNotFound
}

