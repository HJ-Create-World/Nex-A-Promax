package secure

import (
	"bytes"
	"strings"
	"testing"
)

func TestDPAPIRoundtrip(t *testing.T) {
	plain := []byte("secret-key-data 敏感数据 123")
	enc, err := ProtectDPAPI(plain)
	if err != nil { t.Fatal(err) }
	if bytes.Equal(enc, plain) { t.Fatal("cipher == plain") }
	dec, err := UnprotectDPAPI(enc)
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(dec, plain) { t.Fatalf("roundtrip: %q", dec) }

	// 空输入
	if _, err := ProtectDPAPI(nil); err == nil {
		// Windows DPAPI 允许空 blob？允许则解回也要一致
		_ = err
	}
}

func TestHMACSignVerify(t *testing.T) {
	key := []byte("master-key-0123456789abcdef")
	content := []byte(`{"tabId":"t1","messages":[{"role":"user","content":"hi"}]}`)
	raw := SignFile(key, content)
	if !strings.HasPrefix(string(raw), "NEXAHMAC:") { t.Fatal("missing header") }
	got, err := VerifyFile(key, raw)
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(got, content) { t.Fatal("content mismatch") }

	// 篡改 1 字节 → 拒绝
	bad := append([]byte{}, raw...)
	bad[len(bad)-1] ^= 0x01
	if _, err := VerifyFile(key, bad); err == nil { t.Fatal("tampered accepted") }

	// 错 key → 拒绝
	if _, err := VerifyFile([]byte("wrong"), raw); err == nil { t.Fatal("wrong key accepted") }

	// 无头/坏格式 → 拒绝
	if _, err := VerifyFile(key, content); err == nil { t.Fatal("missing header accepted") }
	if _, err := VerifyFile(key, []byte("NEXAHMAC:xxx")); err == nil { t.Fatal("malformed accepted") }
}

func TestDeriveFileKey(t *testing.T) {
	master := []byte("master")
	k1 := DeriveFileKey(master, "a.jsonl")
	k2 := DeriveFileKey(master, "b.jsonl")
	k3 := DeriveFileKey(master, "a.jsonl")
	if bytes.Equal(k1, k2) { t.Fatal("different paths same key") }
	if !bytes.Equal(k1, k3) { t.Fatal("same path different key") }
	if len(k1) != 32 { t.Fatalf("key len: %d", len(k1)) }
}
