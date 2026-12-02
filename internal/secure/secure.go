// Package secure 本地数据加密与完整性（安全红线修复项）：
// - DPAPI（Windows CryptProtectData/CryptUnprotectData，用户级）加密本地敏感库/文件
// - HMAC-SHA256 会话文件验签（防篡改）
// 非 Windows 平台 DPAPI 降级为 base64（仅混淆，文档标注）。
package secure

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// ---- DPAPI ----

type blobHdr struct {
	cbData     uint32
	pbData     *byte
}

var (
	modcrypt32   = syscall.NewLazyDLL("crypt32.dll")
	procProtect  = modcrypt32.NewProc("CryptProtectData")
	procUnprotect = modcrypt32.NewProc("CryptUnprotectData")
)

// 描述串（进 DPAPI entropy 描述，便于识别）
const dpapiDesc = "nex-a-promax"

// ProtectDPAPI 加密（用户作用域；同用户本机可解）
func ProtectDPAPI(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return []byte{}, nil
	}
	if runtime.GOOS != "windows" {
		// 降级：base64（非混淆安全，仅兼容）
		return []byte("B64:" + base64.StdEncoding.EncodeToString(plain)), nil
	}
	in := blobHdr{cbData: uint32(len(plain)), pbData: &plain[0]}
	var out blobHdr
	defer localFree(&out)
	r, _, err := procProtect.Call(
		uintptr(unsafe.Pointer(&in)),
		uintptr(unsafe.Pointer(strPtr(dpapiDesc))), // szDataDescr
		0, 0, 0, // pEntropy / pvReserved / pPromptStruct
		0,       // dwFlags: 用户级
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptProtectData: %w", err)
	}
	return sliceFrom(out), nil
}

// UnprotectDPAPI 解密
func UnprotectDPAPI(cipher []byte) ([]byte, error) {
	if len(cipher) == 0 {
		return []byte{}, nil
	}
	if runtime.GOOS != "windows" {
		if len(cipher) > 4 && string(cipher[:4]) == "B64:" {
			return base64.StdEncoding.DecodeString(string(cipher[4:]))
		}
		return nil, errors.New("not a portable blob")
	}
	in := blobHdr{cbData: uint32(len(cipher)), pbData: &cipher[0]}
	var out blobHdr
	defer localFree(&out)
	r, _, err := procUnprotect.Call(
		uintptr(unsafe.Pointer(&in)),
		0, // ppszDataDescr（不取）
		0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptUnprotectData: %w", err)
	}
	return sliceFrom(out), nil
}

func localFree(b *blobHdr) {
	if b.pbData != nil {
		syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(b.pbData))))
	}
}

func sliceFrom(b blobHdr) []byte {
	if b.pbData == nil || b.cbData == 0 {
		return nil
	}
	out := make([]byte, b.cbData)
	copy(out, unsafe.Slice(b.pbData, b.cbData))
	return out
}

func strPtr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// ---- HMAC 会话验签 ----

// SignFile 计算 HMAC-SHA256(key, content)，输出 hex 头部 "NEXAHMAC:<hex>\n" + content 的完整文件格式
func SignFile(key []byte, content []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(content)
	d := mac.Sum(nil)
	head := append([]byte("NEXAHMAC:"), []byte(fmt.Sprintf("%x", d))...)
	return append(append(head, '\n'), content...)
}

// VerifyFile 校验并返回内容；格式不符或 MAC 不匹配返回 error（fail-closed）
func VerifyFile(key, raw []byte) ([]byte, error) {
	if len(raw) < 10 || string(raw[:9]) != "NEXAHMAC:" {
		return nil, errors.New("session file: missing HMAC header")
	}
	nl := -1
	for i := 9; i < len(raw); i++ {
		if raw[i] == '\n' {
			nl = i
			break
		}
	}
	if nl < 0 {
		return nil, errors.New("session file: malformed HMAC header")
	}
	got := string(raw[9:nl])
	content := raw[nl+1:]
	mac := hmac.New(sha256.New, key)
	mac.Write(content)
	if !hmac.Equal([]byte(got), []byte(fmt.Sprintf("%x", mac.Sum(nil)))) {
		return nil, errors.New("session file: HMAC mismatch (tampered?)")
	}
	return content, nil
}

// DeriveFileKey 从主密钥派生每文件密钥（HMAC(master, path)）
func DeriveFileKey(master []byte, path string) []byte {
	mac := hmac.New(sha256.New, master)
	mac.Write([]byte(path))
	return mac.Sum(nil)
}
