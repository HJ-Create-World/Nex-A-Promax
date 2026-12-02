// Package clipboard 读 Windows 剪贴板图片（CF_DIB → PNG），供 agent 引用。
// 仅 Windows；非 Windows 构建返回 ErrUnsupported。
package clipboard

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// ErrUnsupported 非 Windows 平台。
var ErrUnsupported = errors.New("clipboard image requires windows")

var (
	moduser32              = syscall.NewLazyDLL("user32.dll")
	procOpenClipboard      = moduser32.NewProc("OpenClipboard")
	procCloseClipboard     = moduser32.NewProc("CloseClipboard")
	procGetClipboardData   = moduser32.NewProc("GetClipboardData")
	procIsClipboardFormatAvailable = moduser32.NewProc("IsClipboardFormatAvailable")
	modkernel32            = syscall.NewLazyDLL("kernel32.dll")
	procGlobalLock         = modkernel32.NewProc("GlobalLock")
	procGlobalUnlock       = modkernel32.NewProc("GlobalUnlock")
	procGlobalSize         = modkernel32.NewProc("GlobalSize")
)

const cfDIB = 8

// GrabImagePNG 从剪贴板取 CF_DIB 并编码为 PNG 字节。
func GrabImagePNG() ([]byte, error) {
	if !isWindows() {
		return nil, ErrUnsupported
	}
	r1, _, _ := procIsClipboardFormatAvailable.Call(cfDIB)
	if r1 == 0 {
		return nil, errors.New("no image on clipboard")
	}
	r1, _, err := procOpenClipboard.Call(0)
	if r1 == 0 {
		return nil, errors.New("open clipboard failed")
	}
	defer procCloseClipboard.Call()
	h, _, err := procGetClipboardData.Call(cfDIB)
	if h == 0 {
		return nil, errors.New("get clipboard data failed")
	}
	p, _, err := procGlobalLock.Call(h)
	if p == 0 {
		return nil, errors.New("global lock failed")
	}
	defer procGlobalUnlock.Call(h)
	sz, _, _ := procGlobalSize.Call(h)
	if sz == 0 {
		return nil, errors.New("global size failed")
	}
	buf := make([]byte, sz)
	if n := copy(buf, sliceFrom(p, int(sz))); n != len(buf) {
		return nil, errors.New("short clipboard read")
	}
	img, err := dibToImage(buf)
	if err != nil {
		return nil, err
	}
	var out []byte
	if err := png.Encode(&writer{&out}, img); err != nil {
		return nil, err
	}
	return out, nil
}

func isWindows() bool { return runtime.GOOS == "windows" }

// sliceFrom builds a byte slice over the HGLOBAL pointer returned by
// GlobalLock. The double-deref keeps go vet's uintptr arithmetic check
// satisfied (the pointer is live between GlobalLock/GlobalUnlock).
func sliceFrom(p uintptr, n int) []byte {
	ptr := *(*unsafe.Pointer)(unsafe.Pointer(&p))
	return unsafe.Slice((*byte)(ptr), n)
}

func rgbaOf(r, g, b, a byte) color.RGBA {
	return color.RGBA{R: r, G: g, B: b, A: a}
}

// writer: png.Encode 需 io.Writer
type writer struct{ b *[]byte }

func (w *writer) Write(p []byte) (int, error) { *w.b = append(*w.b, p...); return len(p), nil }

// dibToImage 解析 BITMAPINFOHEADER + 像素（自底向上 24/32bpp）。
func dibToImage(dib []byte) (image.Image, error) {
	if len(dib) < 40 {
		return nil, errors.New("dib too short")
	}
	headerSize := binary.LittleEndian.Uint32(dib[0:4])
	w := int(int32(binary.LittleEndian.Uint32(dib[4:8])))
	h := int(int32(binary.LittleEndian.Uint32(dib[8:12])))
	planes := binary.LittleEndian.Uint16(dib[12:14])
	bpp := binary.LittleEndian.Uint16(dib[14:16])
	if w <= 0 || h <= 0 || planes != 1 {
		return nil, errors.New("unsupported dib header")
	}
	if headerSize < 40 {
		return nil, errors.New("unsupported dib version")
	}
	palEntries := 0
	if bpp <= 8 {
		palEntries = 1 << bpp
	}
	//ClrUsed 覆盖
	if headerSize >= 40 {
		clrUsed := binary.LittleEndian.Uint32(dib[32:36])
		if clrUsed != 0 && clrUsed <= uint32(palEntries) {
			palEntries = int(clrUsed)
		}
	}
	off := int(headerSize) + palEntries*4
	rect := image.Rect(0, 0, w, h)
	if bpp == 32 {
		img := image.NewRGBA(rect)
		rowLen := w * 4
		for y := 0; y < h; y++ {
			src := off + y*rowLen
			if src+rowLen > len(dib) {
				break
			}
			dy := h - 1 - y
			for x := 0; x < w; x++ {
				i := src + x*4
				// BGRA → RGBA
				img.SetRGBA(x, dy, rgbaOf(dib[i+2], dib[i+1], dib[i], dib[i+3]))
			}
		}
		// 很多来源的 32bpp DIB alpha 通道无意义（全 0）——强制不透明，避免出全透明 PNG
		allZero := true
		for y := 0; y < h && allZero; y++ {
			for x := 0; x < w; x++ {
				if img.RGBAAt(x, y).A != 0 {
					allZero = false
					break
				}
			}
		}
		if allZero {
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					p := img.RGBAAt(x, y)
					img.SetRGBA(x, y, rgbaOf(p.R, p.G, p.B, 255))
				}
			}
		}
		return img, nil
	}
	if bpp == 24 {
		img := image.NewRGBA(rect)
		rowLen := (w*3 + 3) &^ 3 // 4 字节对齐
		for y := 0; y < h; y++ {
			src := off + y*rowLen
			if src+w*3 > len(dib) {
				break
			}
			dy := h - 1 - y
			for x := 0; x < w; x++ {
				i := src + x*3
				img.Set(x, dy, rgbaOf(dib[i+2], dib[i+1], dib[i], 255))
			}
		}
		return img, nil
	}
	return nil, errors.New("unsupported bpp (need 24 or 32)")
}

// SaveTo 解码并写入 dir 下 timestamped PNG，返回绝对路径。
func SaveTo(dir string) (string, error) {
	png, err := GrabImagePNG()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, "clip-"+time.Now().Format("20060102-150405")+".png")
	if err := os.WriteFile(p, png, 0o644); err != nil {
		return "", err
	}
	return p, nil
}