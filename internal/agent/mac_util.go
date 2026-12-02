package agent

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
)

// hmacSHA256 计算 HMAC
func hmacSHA256(key, data []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(data)
	return m.Sum(nil)
}

// hmacEqualStr 恒时比较 hex
func hmacEqualStr(got string, want []byte) bool {
	return hmac.Equal([]byte(got), []byte(fmt.Sprintf("%x", want)))
}

// indexByte 找字节位置
func indexByte(b []byte, c byte) int {
	for i, x := range b {
		if x == c {
			return i
		}
	}
	return -1
}
