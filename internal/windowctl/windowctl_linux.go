//go:build linux

package windowctl

/*
#cgo pkg-config: gtk+-3.0

#include <gtk/gtk.h>

static void ratelWindowSetupChrome(void *windowPtr) {
	gtk_window_set_decorated(GTK_WINDOW(windowPtr), FALSE);
}

static void ratelWindowClose(void *windowPtr) {
	gtk_window_close(GTK_WINDOW(windowPtr));
}

static void ratelWindowMinimize(void *windowPtr) {
	gtk_window_iconify(GTK_WINDOW(windowPtr));
}

static void ratelWindowToggleMaximize(void *windowPtr) {
	GtkWindow *window = GTK_WINDOW(windowPtr);
	if (gtk_window_is_maximized(window)) {
		gtk_window_unmaximize(window);
		return;
	}
	gtk_window_maximize(window);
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
