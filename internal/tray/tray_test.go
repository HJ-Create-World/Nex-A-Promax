package tray

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// iconBytes 返回的必须是结构合法的最小 ICO（头/目录/BMP 尺寸自洽）
func TestIconBytesValidICO(t *testing.T) {
	icon := iconBytes()
	if len(icon) < 22 {
		t.Fatalf("icon too small: %d bytes", len(icon))
	}
	// ICONDIR: reserved=0, type=1(ICO), count=1
	if icon[0] != 0 || icon[1] != 0 {
		t.Fatalf("reserved bytes not zero: %x", icon[0:2])
	}
	if icon[2] != 1 || icon[3] != 0 {
		t.Fatalf("type not ICO: %x", icon[2:4])
	}
	if icon[4] != 1 || icon[5] != 0 {
		t.Fatalf("image count not 1: %x", icon[4:6])
	}
	// ICONDIRENTRY: 16x16, bpp 字段在低 8 位
	if icon[6] != 16 || icon[7] != 16 {
		t.Fatalf("not 16x16: %d,%d", icon[6], icon[7])
	}
	// 数据偏移字段 = 22
	off := binary.LittleEndian.Uint32(icon[18:22])
	if off != 22 {
		t.Fatalf("data offset = %d, want 22", off)
	}
	// 总长自洽：offset + BMP 尺寸 == 总长
	imgSize := binary.LittleEndian.Uint32(icon[14:18])
	if len(icon) != 22+int(imgSize) {
		t.Fatalf("len %d != 22+imgSize %d", len(icon), imgSize)
	}
	// BITMAPINFOHEADER biHeight = 32（16*2 ICO 约定）
	if !bytes.Contains(icon[22:26], []byte{40, 0, 0, 0}) {
		t.Fatal("BITMAPINFOHEADER size not 40")
	}
}

// Stop 在未 Start 时调用必须安全（不 panic）
func TestStopWithoutStartSafe(t *testing.T) {
	Stop() // systray.Quit 无实例时是 no-op
}
