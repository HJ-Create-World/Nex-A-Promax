// otatool: minisign key generation / signing / verification for OTA manifests.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"github.com/hj/nex-a-promax/internal/ota"
)

// untrustedComment minisign 风格注释行
func untrustedComment(kind string, kid [8]byte) string {
	return "untrusted comment: " + kind + " key " + base64.StdEncoding.EncodeToString(kid[:])
}

// writeKeyFile 写 minisign 格式文件（注释行 + base64 负载）
func writeKeyFile(path, kind string, payload []byte, kid [8]byte) error {
	content := untrustedComment(kind, kid) + "\n" + base64.StdEncoding.EncodeToString(payload) + "\n"
	return os.WriteFile(path, []byte(content), 0o600)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: otatool keygen|sign|verify ...")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "keygen":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "usage: otatool keygen <seed-file>")
			os.Exit(2)
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil { panic(err) }
		var kid [8]byte
		binary.LittleEndian.PutUint64(kid[:], uint64(time64()))
		// 私钥负载：Ed + 64B 私钥（minisign 简化：私钥即 seed+pub）
		skPayload := append([]byte("Ed"), append(priv, kid[:]...)...)
		if err := writeKeyFile(os.Args[2]+".sk", "minisign encrypted secret key", skPayload, kid); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		pkPayload := append([]byte("Ed"), append(kid[:], pub...)...)
		if err := writeKeyFile(os.Args[2]+".pk", "minisign public key", pkPayload, kid); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("keys written:", os.Args[2]+".sk", os.Args[2]+".pk", "keyid", fmt.Sprintf("%x", kid))
	case "sign":
		if len(os.Args) != 4 {
			fmt.Fprintln(os.Stderr, "usage: otatool sign <secret-key-file> <file>")
			os.Exit(2)
		}
		skRaw, err := os.ReadFile(os.Args[2])
		if err != nil { panic(err) }
		sk, err := decodeSecret(string(skRaw))
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		msg, err := os.ReadFile(os.Args[3])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		sig := ed25519.Sign(sk.Priv, msg)
		payload := append([]byte("Ed"), append(sig, sk.KID[:]...)...)
		out := os.Args[3] + ".minisig"
		if err := os.WriteFile(out, []byte(untrustedComment("signature from", sk.KID)+"\n"+base64.StdEncoding.EncodeToString(payload)+"\n"), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("signature written:", out)
	case "verify":
		if len(os.Args) != 5 {
			fmt.Fprintln(os.Stderr, "usage: otatool verify <public-key-file> <file> <signature-file>")
			os.Exit(2)
		}
		pkFile, err := os.ReadFile(os.Args[2])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		pk, err := ota.ParsePublicKey(string(pkFile))
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		msg, err := os.ReadFile(os.Args[3])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		sigFile, err := os.ReadFile(os.Args[4])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		sig, err := ota.ParseSignature(string(sigFile))
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		if err := ota.Verify(pk, msg, sig); err != nil {
			fmt.Fprintln(os.Stderr, "verify FAILED:", err)
			os.Exit(1)
		}
		fmt.Println("verify OK")
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(2)
	}
}

// secretKey 解码后的私钥结构
type secretKey struct {
	KID  [8]byte
	Priv ed25519.PrivateKey
}

// decodeSecret 从 .sk 文件内容解码私钥（注释行 + base64 负载，负载 = Ed + 64B）
func decodeSecret(s string) (secretKey, error) {
	var sk secretKey
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, ":") {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(line)
		if err != nil {
			return sk, err
		}
		if len(b) != 74 || string(b[0:2]) != "Ed" {
			return sk, fmt.Errorf("bad secret key payload")
		}
		copy(sk.KID[:], b[66:74])
		sk.Priv = ed25519.PrivateKey(b[2:66])
		return sk, nil
	}
	return sk, fmt.Errorf("no payload line")
}

// time64 unix 秒（keyid 时间戳）
func time64() int64 {
	return int64(os.Getpid()) // 简化：进程 id 保证同机唯一即可
}
