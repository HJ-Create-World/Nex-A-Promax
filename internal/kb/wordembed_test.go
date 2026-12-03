package kb

import (
	"math"
	"testing"
)

func TestWordHashEmbedBasics(t *testing.T) {
	v := WordHashEmbed("如何部署应用到服务器")
	if len(v) != 256 {
		t.Fatalf("dim = %d, want 256", len(v))
	}
	var norm float64
	for _, x := range v {
		norm += float64(x) * float64(x)
	}
	if math.Abs(math.Sqrt(norm)-1) > 1e-5 {
		t.Fatalf("norm = %v, want ~1", math.Sqrt(norm))
	}
	v2 := WordHashEmbed("如何部署应用到服务器")
	if Cosine(v, v2) != 1 {
		t.Fatal("not deterministic")
	}
}

func TestWordHashEmbedSemantic(t *testing.T) {
	same1 := WordHashEmbed("服务器部署指南：如何将应用上线")
	same2 := WordHashEmbed("应用部署到服务器的方法")
	diff := WordHashEmbed("红烧肉的做法与配料")
	cSame := Cosine(same1, same2)
	cDiff := Cosine(same1, diff)
	if cSame <= cDiff {
		t.Fatalf("same-topic %.3f should outrank different-topic %.3f", cSame, cDiff)
	}
	if cSame < 0.15 {
		t.Fatalf("same-topic similarity too low: %.3f", cSame)
	}
}

func TestWordHashEmbedWordOrder(t *testing.T) {
	a := WordHashEmbed("猫追狗")
	b := WordHashEmbed("狗追猫")
	if Cosine(a, b) >= 0.999 {
		t.Fatal("word order should matter (bigrams)")
	}
}

func TestWordEmbedEmpty(t *testing.T) {
	v := WordHashEmbed("")
	for _, x := range v {
		if x != 0 {
			t.Fatal("empty text should give zero vector")
		}
	}
}