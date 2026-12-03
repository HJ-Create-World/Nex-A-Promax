package ota

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
)

// minisign 文件格式（两行注释 + base64 负载）：
//   公钥负载 = "Ed" (2B) + keyid (8B) + pubkey (32B) = 42B
//   签名负载 = "Ed" (2B) + sig (64B) + keyid (8B) = 74B

var (
	errBadPubKey   = errors.New("minisign: bad public key file")
	errBadSignature = errors.New("minisign: bad signature file")
	errKeyIDMismatch = errors.New("minisign: key id mismatch")
	errSigInvalid    = errors.New("minisign: signature does not verify")
)

// PublicKey minisign 公钥（解析自公钥文件全文）
type PublicKey struct {
	KeyID [8]byte
	Pub   ed25519.PublicKey
}

// Signature minisign 签名（解析自签名文件全文）
type Signature struct {
	KeyID [8]byte
	Sig   []byte
}

// payloadOf 去掉注释行取 base64 负载解码
func payloadOf(s string, want int) ([]byte, error) {
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, ":") {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(line)
		if err != nil {
			return nil, err
		}
		if len(b) != want {
			return nil, errors.New("minisign: bad payload length")
		}
		return b, nil
	}
	return nil, errors.New("minisign: no payload line")
}

// ParsePublicKey 解析 minisign 公钥文件内容
func ParsePublicKey(s string) (PublicKey, error) {
	var pk PublicKey
	b, err := payloadOf(s, 42)
	if err != nil {
		return pk, errBadPubKey
	}
	if string(b[0:2]) != "Ed" {
		return pk, errBadPubKey
	}
	copy(pk.KeyID[:], b[2:10])
	pk.Pub = ed25519.PublicKey(b[10:42])
	return pk, nil
}

// ParseSignature 解析 minisign 签名文件内容
func ParseSignature(s string) (Signature, error) {
	var sig Signature
	b, err := payloadOf(s, 74)
	if err != nil {
		return sig, errBadSignature
	}
	if string(b[0:2]) != "Ed" {
		return sig, errBadSignature
	}
	sig.Sig = b[2:66]
	copy(sig.KeyID[:], b[66:74])
	return sig, nil
}

// Verify 校验：keyid 必须匹配 + ed25519 验签
func Verify(pk PublicKey, msg []byte, sig Signature) error {
	if sig.KeyID != pk.KeyID {
		return errKeyIDMismatch
	}
	if !ed25519.Verify(pk.Pub, msg, sig.Sig) {
		return errSigInvalid
	}
	return nil
}

// verifyUpdate 对 manifest 负载 + 附带签名做验签（manifest.Signature 为 minisign 签名文件内容）
func verifyUpdate(pubFile, sigFile string, payload []byte) error {
	pk, err := ParsePublicKey(pubFile)
	if err != nil {
		return err
	}
	sig, err := ParseSignature(sigFile)
	if err != nil {
		return err
	}
	return Verify(pk, payload, sig)
}

// binary.BigEndian 用于 keyid 数值比较场景（保留导入占位，实际不用则删）
var _ = binary.BigEndian
