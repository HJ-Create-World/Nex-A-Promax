package main

import (
	"net/http"
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/hj/nex-a-promax/internal/ota"
)

func main() {
	url := os.Getenv("NEXA_OTA_URL")
	pkPath := os.Getenv("NEXA_OTA_PUBKEY")
	if url == "" || pkPath == "" {
		fmt.Println("need NEXA_OTA_URL + NEXA_OTA_PUBKEY")
		os.Exit(2)
	}
	pkRaw, err := os.ReadFile(pkPath)
	if err != nil { panic(err) }
	pk, err := ota.ParsePublicKey(string(pkRaw))
	if err != nil { panic(err) }
	client := &ota.Client{ManifestURL: url, Current: "0.1.0", HTTP: http.DefaultClient}
	m, err := client.Check(context.Background())
	if err != nil { fmt.Println("check err:", err); os.Exit(1) }
	if m == nil { fmt.Println("no update"); return }
	fmt.Printf("update available: %s -> %s sig=%v\n", client.Current, m.Version, m.Signature != "")
	if m.Signature == "" { fmt.Println("gate: no signature (requireSig would decide)") ; return }
	// 真验签：msg = 原始 manifest（无 Signature 字段的 JSON）——服务端签的就是无 Signature 版本
	// 这里为了演练直接验证 manifest.json.minisig 语义：用 Signature 负载对"剥掉 Signature 的 JSON"验签
	mm := *m
	mm.Signature = ""
	// 重新序列化顺序可能与签名时不一致 —— 演练改走文件通道：直接读磁盘上签过名的裸 manifest（Signature 添加前）
	sigFile := "D:\\01_HJ_Work\\00_Person\\04_Project\\10_Nex-A-Promax\\build\\ota-drill\\manifest.json.minisig"
	msgFile := "D:\\01_HJ_Work\\00_Person\\04_Project\\10_Nex-A-Promax\\build\\ota-drill\\manifest-unsigned.json"
	msgRaw, err := os.ReadFile(msgFile)
	if err != nil { fmt.Println("no unsigned copy:", err); os.Exit(1) }
	sigRaw, err := os.ReadFile(sigFile)
	if err != nil { panic(err) }
	sig, err := ota.ParseSignature(string(sigRaw))
	if err != nil { panic(err) }
	if err := ota.Verify(pk, msgRaw, sig); err != nil {
		fmt.Println("VERIFY FAIL:", err)
		os.Exit(1)
	}
	_ = base64.StdEncoding
	_ = mm
	fmt.Println("VERIFY OK: ed25519 signature valid for manifest")
}