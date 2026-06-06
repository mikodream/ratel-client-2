//go:build darwin

package windowctl

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#include <Cocoa/Cocoa.h>

static void ratelWindowSetupChrome(void *windowPtr) {
	NSWindow *window = (NSWindow *)windowPtr;
	[window setTitleVisibility:NSWindowTitleHidden];
	[window setTitlebarAppearsTransparent:YES];
	[window setStyleMask:[window styleMask] | NSWindowStyleMaskFullSizeContentView];
	[[window standardWindowButton:NSWindowCloseButton] setHidden:YES];
	[[window standardWindowButton:NSWindowMiniaturizeButton] setHidden:YES];
	[[window standardWindowButton:NSWindowZoomButton] setHidden:YES];
}

static void ratelWindowStartDrag(void *windowPtr) {
	NSWindow *window = (NSWindow *)windowPtr;
	NSEvent *event = [NSApp currentEvent];
	if (event != nil) {
		[window performWindowDragWithEvent:event];
	}
}

static void ratelWindowClose(void *windowPtr) {
	NSWindow *window = (NSWindow *)windowPtr;
	[window performClose:nil];
}

static void ratelWindowMinimize(void *windowPtr) {
	NSWindow *window = (NSWindow *)windowPtr;
	[window miniaturize:nil];
}

static void ratelWindowToggleMaximize(void *windowPtr) {
	NSWindow *window = (NSWindow *)windowPtr;
	[window zoom:nil];
}
*/
import "C"

import webview "github.com/webview/webview_go"

type controller struct {
	w webview.WebView
}

func newController(w webview.WebView) Controller {
	return &controller{w: w}
}

func (c *controller) SetupChrome() error {
	C.ratelWindowSetupChrome(c.w.Window())
	return nil
}

func (c *controller) StartDrag() error {
	c.w.Dispatch(func() {
		C.ratelWindowStartDrag(c.w.Window())
	})
	return nil
}

func (c *controller) Close() error {
	c.w.Dispatch(func() {
		C.ratelWindowClose(c.w.Window())
	})
	return nil
}

func (c *controller) Minimize() error {
	c.w.Dispatch(func() {
		C.ratelWindowMinimize(c.w.Window())
	})
	return nil
}

func (c *controller) ToggleMaximize() error {
	c.w.Dispatch(func() {
		C.ratelWindowToggleMaximize(c.w.Window())
	})
	return nil
}
