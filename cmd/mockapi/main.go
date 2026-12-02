package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// mock openai-compat：回固定回复（可经 --reply 指定），验证 exe 全链路
func main() {
	addr := ":18101"
	reply := "mock-reply-ok"
	for i, a := range os.Args {
		if a == "--addr" && i+1 < len(os.Args) { addr = os.Args[i+1] }
		if a == "--reply" && i+1 < len(os.Args) { reply = os.Args[i+1] }
	}

	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("HIT /v1/chat/completions from %s model-body-len=%d", r.RemoteAddr, r.ContentLength);
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		f := w.(http.Flusher)
		parts := []string{reply}
		for _, p := range strings.Split(reply, " ") {
			parts = append(parts, p)
		}
		parts = []string{reply}
		for _, p := range parts {
			b, _ := json.Marshal(map[string]any{"choices": []map[string]any{{"delta": map[string]any{"content": p}}}})
			fmt.Fprint(w, "data: "+string(b)+"\n\n")
			f.Flush()
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
		f.Flush()
	})

	log.Printf("mock openai-compat listening on %s", addr)
	srv := &http.Server{Addr: addr, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}