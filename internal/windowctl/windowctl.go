package windowctl

import webview "github.com/webview/webview_go"

type Controller interface {
	SetupChrome() error
	StartDrag() error
	Close() error
	Minimize() error
	ToggleMaximize() error
}

func New(w webview.WebView) Controller {
	return newController(w)
}
