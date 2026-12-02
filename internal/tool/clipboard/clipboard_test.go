package clipboard

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

// 合成 2x1 32bpp 自底向上 DIB：像素 [红, 蓝]
func testDIB32() []byte {
	dib := make([]byte, 40+8)
	dib[0] = 40 // headerSize
	dib[4] = 2 // width
	dib[8] = 1 // height
	dib[12] = 1 // planes
	dib[14] = 32 // bpp
	// 行 0（=显示最后一行，只有 1 行）：B G R A
	dib[40] = 255 // 像素0: B=255 → 蓝（BGRA 布局 i+0=B）
	dib[46] = 255 // 像素1: R=255 → 红（BGRA 布局 i+2=R）
	return dib
}

func TestDIBToImage32(t *testing.T) {
	img, err := dibToImage(testDIB32())
	if err != nil {
		t.Fatal(err)
	}
	b := img.At(0, 0)
	r, g, bl, a := b.RGBA()
	// alpha 全 0 的 DIB 被强制不透明：B=255 → bl=0xffff（本机 Go color.RGBA.RGBA() 无预乘，8→16 位直扩展）
	if r != 0 || g != 0 || bl != 0xffff || a != 0xffff {
		t.Fatalf("pixel(0,0) want blue, got %v %v %v %v", r, g, bl, a)
	}
	p := img.At(1, 0)
	r, g, bl, a = p.RGBA()
	if r != 0xffff || g != 0 || bl != 0 || a != 0xffff {
		t.Fatalf("pixel(1,0) want red, got %v %v %v %v", r, g, bl, a)
	}
}

func TestDIBTooShort(t *testing.T) {
	if _, err := dibToImage([]byte{1, 2, 3}); err == nil {
		t.Fatal("want error for short dib")
	}
}

func TestPNGEncodeRoundtrip(t *testing.T) {
	img, err := dibToImage(testDIB32())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	dec, err := png.Decode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	_, ok := color.RGBAModel.Convert(dec.At(0, 0)).(color.RGBA)
	if !ok {
		t.Fatal("decoded pixel not RGBA")
	}
}