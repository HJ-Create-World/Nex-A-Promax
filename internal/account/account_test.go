package account

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	return NewStore(dir)
}

func TestRegisterFirstAdmin(t *testing.T) {
	s := newTestStore(t)
	u, err := s.Register("alice", "Alice", "secret123")
	if err != nil { t.Fatal(err) }
	if u.Role != "admin" { t.Fatalf("role=%s want admin", u.Role) }
	if u.Hash != "" || u.Salt != "" { t.Fatal("credentials leaked in return") }
	n, _ := s.Count()
	if n != 1 { t.Fatalf("count=%d", n) }
}

func TestSecondUserIsMember(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Register("alice", "", "secret123"); err != nil { t.Fatal(err) }
	u, err := s.Register("bob", "Bob", "secret456")
	if err != nil { t.Fatal(err) }
	if u.Role != "member" { t.Fatalf("role=%s want member", u.Role) }
}

func TestRegisterValidation(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Register("", "", "secret123"); !errors.Is(err, ErrNameRequired) { t.Fatal(err) }
	if _, err := s.Register("a", "", "123"); !errors.Is(err, ErrWeakPassword) { t.Fatal(err) }
	if _, err := s.Register("a", "", "secret123"); err != nil { t.Fatal(err) }
	if _, err := s.Register("A", "", "secret789"); !errors.Is(err, ErrUserExists) { t.Fatal(err) } // case-fold 冲突
}

func TestLoginOk(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Register("alice", "", "secret123"); err != nil { t.Fatal(err) }
	u, err := s.Login("alice", "secret123")
	if err != nil { t.Fatal(err) }
	if u.LastLoginAt.IsZero() { t.Fatal("LastLoginAt not updated") }
}

func TestLoginBad(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Register("alice", "", "secret123"); err != nil { t.Fatal(err) }
	if _, err := s.Login("alice", "wrong"); !errors.Is(err, ErrBadCredentials) { t.Fatal(err) }
	if _, err := s.Login("ghost", "secret123"); !errors.Is(err, ErrBadCredentials) { t.Fatal(err) }
}

func TestDisabledLogin(t *testing.T) {
	s := newTestStore(t)
	u, _ := s.Register("alice", "", "secret123")
	if err := s.SetDisabled(u.ID, true); err != nil { t.Fatal(err) }
	if _, err := s.Login("alice", "secret123"); !errors.Is(err, ErrDisabled) { t.Fatal(err) }
	if err := s.SetDisabled(u.ID, false); err != nil { t.Fatal(err) }
	if _, err := s.Login("alice", "secret123"); err != nil { t.Fatal(err) }
}

func TestSetDisabledGhost(t *testing.T) {
	s := newTestStore(t)
	if err := s.SetDisabled("nope", true); !errors.Is(err, ErrUserNotFound) { t.Fatal(err) }
}

func TestListRedacted(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Register("alice", "", "secret123"); err != nil { t.Fatal(err) }
	us, err := s.List()
	if err != nil { t.Fatal(err) }
	if len(us) != 1 || us[0].Hash != "" || us[0].Salt != "" { t.Fatal("List leaked credentials") }
}

func TestPersistence(t *testing.T) {
	dir := t.TempDir()
	s1 := NewStore(dir)
	if _, err := s1.Register("alice", "", "secret123"); err != nil { t.Fatal(err) }
	// 同目录新 Store（模拟重启）
	s2 := NewStore(filepath.Join(dir, "..") /*same dir via path join*/)
	_ = s2
	s2 = NewStore(dir)
	if _, err := s2.Login("alice", "secret123"); err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(dir, "accounts.json")); err != nil { t.Fatal(err) }
}

func TestChangePassword(t *testing.T) {
	s := newTestStore(t)
	u, _ := s.Register("alice", "", "secret123")
	if err := s.ChangePassword(u.ID, "wrongpw", "newpass456"); !errors.Is(err, ErrBadCredentials) { t.Fatal(err) }
	if err := s.ChangePassword(u.ID, "secret123", "123"); !errors.Is(err, ErrWeakPassword) { t.Fatal(err) }
	if err := s.ChangePassword(u.ID, "secret123", "newpass456"); err != nil { t.Fatal(err) }
	if _, err := s.Login("alice", "newpass456"); err != nil { t.Fatal(err) }
	if _, err := s.Login("alice", "secret123"); !errors.Is(err, ErrBadCredentials) { t.Fatal(err) }
}

func TestResetPassword(t *testing.T) {
	s := newTestStore(t)
	u, _ := s.Register("alice", "", "secret123")
	if err := s.ResetPassword(u.ID, "resetpass1"); err != nil { t.Fatal(err) }
	if _, err := s.Login("alice", "resetpass1"); err != nil { t.Fatal(err) }
	if err := s.ResetPassword("ghost", "resetpass1"); !errors.Is(err, ErrUserNotFound) { t.Fatal(err) }
}

func TestDeleteAccount(t *testing.T) {
	s := newTestStore(t)
	u, _ := s.Register("alice", "", "secret123")
	if _, err := s.Register("bob", "", "secret456"); err != nil { t.Fatal(err) }
	if err := s.Delete(u.ID); err != nil { t.Fatal(err) }
	if _, err := s.Login("alice", "secret123"); !errors.Is(err, ErrBadCredentials) { t.Fatal(err) }
	n, _ := s.Count()
	if n != 1 { t.Fatalf("count=%d want 1", n) }
	if err := s.Delete(u.ID); !errors.Is(err, ErrUserNotFound) { t.Fatal(err) }
}

