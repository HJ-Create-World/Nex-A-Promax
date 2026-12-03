package ota

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// mkPub/mkSig 构造 minisign 格式字符串（测试辅助）
func mkPub(keyID uint64, pub ed25519.PublicKey) string {
	b := make([]byte, 0, 42)
	b = append(b, "Ed"...)
	b = binary.BigEndian.AppendUint64(b, keyID)
	b = append(b, pub...)
	return "untrusted comment: test\n" + base64.StdEncoding.EncodeToString(b)
}

func mkSig(keyID uint64, sig []byte) string {
	b := make([]byte, 0, 74)
	b = append(b, "Ed"...)
	b = append(b, sig...)
	b = binary.BigEndian.AppendUint64(b, keyID)
	return "untrusted comment: test\n" + base64.StdEncoding.EncodeToString(b)
}

func TestMinisignVerify(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	msg := []byte(`{"version":"1.2.3"}`)
	s := ed25519.Sign(priv, msg)

	pk, err := ParsePublicKey(mkPub(0x0102, pub))
	if err != nil {
		t.Fatal(err)
	}
	sig, err := ParseSignature(mkSig(0x0102, s))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(pk, msg, sig); err != nil {
		t.Fatalf("want ok, got %v", err)
	}

	// keyid 不匹配
	badsig, _ := ParseSignature(mkSig(0x9999, s))
	if err := Verify(pk, msg, badsig); err != errKeyIDMismatch {
		t.Fatalf("want errKeyIDMismatch, got %v", err)
	}

	// 内容被篡改
	if err := Verify(pk, []byte(`{"version":"9.9.9"}`), sig); err != errSigInvalid {
		t.Fatalf("want errSigInvalid, got %v", err)
	}

	// 坏负载长度（截断）
	short := base64.StdEncoding.EncodeToString([]byte("Ed0123456789too-short"))
	if _, err := ParsePublicKey("untrusted comment: x\n" + short); err == nil {
		t.Fatal("want error on short payload")
	}

	// 无负载行
	if _, err := ParsePublicKey("untrusted comment: x\n\n"); err == nil {
		t.Fatal("want error on empty payload")
	}

	// 注释行被跳过（多行注释 + 空行）
	multi := "untrusted comment: a\n\n" + mkPub(0x0102, pub)[strings.Index(mkPub(0x0102, pub), "\n")+1:]
	if _, err := ParsePublicKey(multi); err != nil {
		t.Fatalf("want skip comments ok, got %v", err)
	}
}

func TestApplyVerified(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)

	payload := func(m Manifest) string {
		mm := m
		mm.Signature = ""
		b, _ := json.Marshal(mm)
		return string(b)
	}

	mk := func(sig string) Manifest {
		return Manifest{Version: "2.0.0", URL: "https://example.com/app.exe", Signature: sig}
	}

	pubFile := mkPub(0x0102, pub)
	s := ed25519.Sign(priv, []byte(payload(mk("placeholder"))))
	sigFile := mkSig(0x0102, s)
	c := &Client{Current: "1.0.0", HTTP: http.DefaultClient}

	// 1) 无签名 + 不强制 → 放行
	if err := c.verifyGate(mk(""), pubFile, false); err != nil {
		t.Fatalf("unsigned passthrough want ok, got %v", err)
	}
	// 2) 无签名 + requireSig → 拒
	if err := c.verifyGate(mk(""), pubFile, true); err == nil {
		t.Fatal("want reject unsigned when requireSig")
	}
	// 3) 有签名验签通过 → 放行
	if err := c.verifyGate(mk(sigFile), pubFile, true); err != nil {
		t.Fatalf("signed want ok, got %v", err)
	}
	// 4) 公钥空 + 有签名 → 拒
	if err := c.verifyGate(mk(sigFile), "", true); err == nil {
		t.Fatal("want reject when no pubkey configured")
	}
	// 5) payload 被篡改 → 拒
	tampered := mk(sigFile)
	tampered.Notes = "tampered"
	if err := c.verifyGate(tampered, pubFile, true); err == nil {
		t.Fatal("want reject tampered payload")
	}
	// 6) keyid 不匹配的签名（正确 key、错误 keyid）→ 拒
	if err := c.verifyGate(mk(mkSig(0x9999, s)), pubFile, true); err != errKeyIDMismatch {
		t.Fatalf("want errKeyIDMismatch, got %v", err)
	}
	// 7) 错误密钥签名（正确 keyid）→ errSigInvalid
	_, priv2, _ := ed25519.GenerateKey(rand.Reader)
	s2 := ed25519.Sign(priv2, []byte(payload(mk("placeholder"))))
	if err := c.verifyGate(mk(mkSig(0x0102, s2)), pubFile, true); err != errSigInvalid {
		t.Fatalf("want errSigInvalid, got %v", err)
	}
	_ = priv
}
