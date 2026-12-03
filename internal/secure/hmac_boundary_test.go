package secure

import (
	"bytes"
	"strings"
	"testing"
)

// 篡改 payload：校验失败
func TestVerifyTamperedPayload(t *testing.T) {
	key := []byte("master-key")
	signed := SignFile(key, []byte("line1\nline2"))
	// 翻转 payload 最后一个字节
	signed[len(signed)-1] ^= 0x01
	if _, err := VerifyFile(key, signed); err == nil {
		t.Fatal("want error for tampered payload")
	}
}

// 篡改 mac 前缀：校验失败
func TestVerifyTamperedMAC(t *testing.T) {
	key := []byte("master-key")
	signed := SignFile(key, []byte("data"))
	signed[0] ^= 0xFF
	if _, err := VerifyFile(key, signed); err == nil {
		t.Fatal("want error for tampered mac")
	}
}

// 错 key：校验失败
func TestVerifyWrongKey(t *testing.T) {
	signed := SignFile([]byte("key-a"), []byte("data"))
	if _, err := VerifyFile([]byte("key-b"), signed); err == nil {
		t.Fatal("want error for wrong key")
	}
}

// 截断输入：太短/空输入拒绝（不是 panic）
func TestVerifyTruncatedInput(t *testing.T) {
	key := []byte("master-key")
	for _, bad := range [][]byte{nil, {}, []byte("ab"), []byte("12345")} {
		if _, err := VerifyFile(key, bad); err == nil {
			t.Fatalf("want error for truncated input %q", bad)
		}
	}
}

// 空 payload 可以正常 sign/verify 往返
func TestSignVerifyEmptyPayload(t *testing.T) {
	key := []byte("master-key")
	signed := SignFile(key, nil)
	got, err := VerifyFile(key, signed)
	if err != nil {
		t.Fatalf("empty payload roundtrip: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("want empty payload back, got %d bytes", len(got))
	}
}

// 派生 key 按路径不同而不同；同路径稳定
func TestDeriveFileKeyDistinct(t *testing.T) {
	master := []byte("m")
	a := DeriveFileKey(master, "sessions/t1.jsonl")
	b := DeriveFileKey(master, "sessions/t2.jsonl")
	c := DeriveFileKey(master, "sessions/t1.jsonl")
	if bytes.Equal(a, b) {
		t.Fatal("different paths must derive different keys")
	}
	if !bytes.Equal(a, c) {
		t.Fatal("same path must derive stable key")
	}
}

// mac 前缀格式：hex 小写 + 分隔符（sanity）
// mac 前缀格式：NEXAHMAC: 头 + hex 小写 mac（sanity）
func TestSignFormat(t *testing.T) {
	key := []byte("master-key")
	signed := SignFile(key, []byte("data"))
	if !bytes.HasPrefix(signed, []byte("NEXAHMAC:")) {
		t.Fatalf("missing NEXAHMAC header, got %q", string(signed[:20]))
	}
	nl := bytes.IndexByte(signed, '\n')
	if nl < 10 {
		t.Fatal("malformed header: no newline after mac")
	}
	mac := string(signed[9:nl])
	if len(mac) != 64 {
		t.Fatalf("want 64-char sha256 hex mac, got %d chars", len(mac))
	}
	if strings.ToLower(mac) != mac {
		t.Fatal("mac should be lowercase hex")
	}
}