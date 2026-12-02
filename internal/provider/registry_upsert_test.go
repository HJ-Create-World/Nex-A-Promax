package provider

import (
	"strings"
	"testing"
)

func TestUpsertValidation(t *testing.T) {
	r := NewRegistry()
	if err := r.Upsert(ProviderConfig{ID: "", Wire: WireOpenAICompat, BaseURL: "https://x", Model: "m"}); err == nil {
		t.Fatal("empty id should fail")
	}
	if err := r.Upsert(ProviderConfig{ID: "x", Wire: "bogus", BaseURL: "https://x", Model: "m"}); err == nil {
		t.Fatal("bad wire should fail")
	}
	if err := r.Upsert(ProviderConfig{ID: "x", Wire: WireOpenAICompat, BaseURL: "ftp://x", Model: "m"}); err == nil {
		t.Fatal("non-http baseURL should fail")
	}
	if err := r.Upsert(ProviderConfig{ID: "x", Wire: WireAnthropic, BaseURL: "https://x", Model: "m"}); err == nil {
		t.Fatal("anthropic wire should be rejected (not implemented)")
	}
	if err := r.Upsert(ProviderConfig{ID: "x", Wire: WireOpenAICompat, BaseURL: "http://127.0.0.1:1", Model: ""}); err == nil {
		t.Fatal("empty model should fail")
	}
	if err := r.Upsert(ProviderConfig{ID: "x", Wire: WireOpenAICompat, BaseURL: "http://127.0.0.1:1", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	if got, err := r.Default(); err != nil || got.Model != "m" {
		t.Fatalf("default should be the first upserted, got %+v", got)
	}
	if !strings.Contains(r.List()[0].ID, "x") {
		t.Fatal("upserted provider missing from list")
	}
}

func TestDeleteProtection(t *testing.T) {
	r := NewRegistry()
	for _, p := range BuiltinPresets {
		r.Register(p)
	}
	if err := r.Delete("deepseek"); err == nil {
		t.Fatal("builtin delete should fail")
	}
	if err := r.Delete("ghost"); err == nil {
		t.Fatal("missing delete should fail")
	}
	if err := r.Upsert(ProviderConfig{ID: "custom1", Wire: WireOpenAICompat, BaseURL: "https://x", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete("custom1"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get("custom1"); err == nil {
		t.Fatal("deleted provider should be gone")
	}
}