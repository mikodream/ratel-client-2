//go:build windows

package windowctl

import (
	"syscall"
	"unsafe"

	webview "github.com/webview/webview_go"
)

const (
	swMinimize = 6
	swRestore  = 9

	monitorDefaultToNearest = 2
	swpNoZOrder             = 0x0004
	swpNoActivate           = 0x0010
	htCaption               = 2
	wmClose                 = 0x0010
	wmNCLButtonDown         = 0x00A1
)

var (
	user32                = syscall.NewLazyDLL("user32.dll")
	procGetMonitorInfoW   = user32.NewProc("GetMonitorInfoW")
	procGetWindowRect     = user32.NewProc("GetWindowRect")
	procMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	procReleaseCapture    = user32.NewProc("ReleaseCapture")
	procSendMessageW      = user32.NewProc("SendMessageW")
	procPostMessageW      = user32.NewProc("PostMessageW")
	procSetWindowPos      = user32.NewProc("SetWindowPos")
	procShowWindow        = user32.NewProc("ShowWindow")
)

type rect struct {
	left   int32
	top    int32
	right  int32
	bottom int32
}

type monitorInfo struct {
	cbSize    uint32
	rcMonitor rect
	rcWork    rect
	dwFlags   uint32
}

type controller struct {
	w           webview.WebView
	maximized   bool
	restoreRect rect
}

func newController(w webview.WebView) Controller {
	return &controller{w: w}
}

func (c *controller) SetupChrome() error {
	return nil
}

func (c *controller) StartDrag() error {
	c.w.Dispatch(func() {
		hwnd := uintptr(c.w.Window())
		_, _, _ = procReleaseCapture.Call()
		_, _, _ = procSendMessageW.Call(hwnd, wmNCLButtonDown, htCaption, 0)
	})
	return nil
}

func (c *controller) Close() error {
	c.w.Dispatch(func() {
		hwnd := uintptr(c.w.Window())
		_, _, _ = procPostMessageW.Call(uintptr(hwnd), wmClose, 0, 0)
	})
	return nil
}

func (c *controller) Minimize() error {
	c.w.Dispatch(func() {
		hwnd := uintptr(c.w.Window())
		_, _, _ = procShowWindow.Call(uintptr(hwnd), swMinimize)
	})
	return nil
}

func (c *controller) ToggleMaximize() error {
	c.w.Dispatch(func() {
		hwnd := uintptr(c.w.Window())
		if c.maximized {
			restoreWidth := uintptr(c.restoreRect.right - c.restoreRect.left)
			restoreHeight := uintptr(c.restoreRect.bottom - c.restoreRect.top)
			_, _, _ = procSetWindowPos.Call(
				hwnd,
				0,
				uintptr(c.restoreRect.left),
				uintptr(c.restoreRect.top),
				restoreWidth,
				restoreHeight,
				swpNoZOrder|swpNoActivate,
			)
			c.maximized = false
			return
		}

		_, _, _ = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&c.restoreRect)))
		monitor, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
		info := monitorInfo{cbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
		_, _, _ = procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&info)))

		workWidth := uintptr(info.rcWork.right - info.rcWork.left)
		workHeight := uintptr(info.rcWork.bottom - info.rcWork.top)
		_, _, _ = procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(info.rcWork.left),
			uintptr(info.rcWork.top),
			workWidth,
			workHeight,
			swpNoZOrder|swpNoActivate,
		)
		c.maximized = true
	})
	return nil
}
