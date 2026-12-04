// Package tray 系统托盘（M4 打磨）：菜单 = 打开主窗口 / 检查更新 / 退出。
// systray.Run 放独立 goroutine；Quit 由 app shutdown 调 Stop。
package tray

import (
	"github.com/getlantern/systray"
)

// Actions 托盘菜单触发的宿主动作（由 App 注入，均为异步安全）
type Actions struct {
	Show       func() // 唤起主窗口
	CheckUpd   func() // 检查更新
	Quit       func() // 退出应用
}

var (
	actions Actions
	ready   = make(chan struct{})
)

// Start 启动托盘（非阻塞；阻塞部分在内部 goroutine）
func Start(a Actions) {
	actions = a
	go systray.Run(onReady, onExit)
}

// Stop 退出托盘（app shutdown 调用）
func Stop() {
	systray.Quit()
}

func onReady() {
	// 内嵌 16x16 单色 ICO（最小合法头 + 单像素图，Windows 会拉伸）
	systray.SetIcon(iconBytes())
	systray.SetTitle("Nex-A")
	systray.SetTooltip("Nex-A-Promax — AI Agent 工作台")

	mShow := systray.AddMenuItem("打开主窗口", "Show Nex-A window")
	mUpd := systray.AddMenuItem("检查更新", "Check for updates")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "Quit Nex-A")

	close(ready)

	for {
		select {
		case <-mShow.ClickedCh:
			if actions.Show != nil {
				actions.Show()
			}
		case <-mUpd.ClickedCh:
			if actions.CheckUpd != nil {
				actions.CheckUpd()
			}
		case <-mQuit.ClickedCh:
			if actions.Quit != nil {
				actions.Quit()
			}
			return
		}
	}
}

func onExit() {}

// iconBytes 生成最小合法 ICO（16x16 32bpp，纯色）——无外部资源文件。
func iconBytes() []byte {
	// ICO header: 6 bytes + 1 dir entry 16 bytes
	// BMP: BITMAPINFOHEADER 40 bytes + 16x16x4bpp XOR + AND mask
	w, h := 16, 16
	pixelCount := w * h
	xorSize := pixelCount * 4
	andSize := (w + 7) / 8 * h // 每行按字节对齐
	imgSize := 40 + xorSize + andSize

	buf := make([]byte, 0, 6+16+imgSize)
	// ICONDIR
	buf = append(buf, 0, 0, 1, 0, 1, 0)
	// ICONDIRENTRY
	buf = append(buf, byte(w), byte(h), 0, 0, 0, 0, 0, 0)
	buf = append(buf, byte(imgSize), byte(imgSize>>8), byte(imgSize>>16), byte(imgSize>>24))
	buf = append(buf, 22, 0, 0, 0) // offset
	// BITMAPINFOHEADER（biHeight=双倍，ICO 约定）
	buf = append(buf, 40, 0, 0, 0)
	buf = append(buf, byte(w), 0, 0, 0)
	buf = append(buf, byte(h*2), 0, 0, 0)
	buf = append(buf, 1, 0, 32, 0) // planes/bpp
	buf = append(buf, 0, 0, 0, 0)  // compression BI_RGB
	for i := 0; i < 5; i++ { // 补齐 BITMAPINFOHEADER 剩余 20 字节（共 40）
		buf = append(buf, 0, 0, 0, 0)
	}
	// XOR：BGRA 从下往上（底部对齐无所谓纯色），用主题蓝 #4A90D9
	for i := 0; i < pixelCount; i++ {
		buf = append(buf, 0xD9, 0x90, 0x4A, 0xFF)
	}
	// AND mask 全 0（全不透明）
	for i := 0; i < andSize; i++ {
		buf = append(buf, 0)
	}
	return buf
}
