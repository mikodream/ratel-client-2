package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"runtime"
	"time"

	"ratel-win/internal/appstate"
	"ratel-win/internal/windowctl"

	webview "github.com/webview/webview_go"
)

//go:embed vue-client/dist
var embeddedDist embed.FS

func main() {
	distFS, err := fs.Sub(embeddedDist, "vue-client/dist")
	if err != nil {
		panic(fmt.Errorf("open embedded dist: %w", err))
	}

	serverURL, shutdown, err := startStaticServer(distFS)
	if err != nil {
		panic(fmt.Errorf("start asset server: %w", err))
	}
	defer shutdown()

	w := webview.New(false)
	defer w.Destroy()

	w.SetTitle("Ratel Workbench")
	w.SetSize(1280, 840, webview.HintNone)
	w.Init(buildInitScript(runtime.GOOS))

	controller := windowctl.New(w)
	if err := controller.SetupChrome(); err != nil {
		panic(fmt.Errorf("setup chrome: %w", err))
	}
	mustBind(w, "windowClose", controller.Close)
	mustBind(w, "windowMinimize", controller.Minimize)
	mustBind(w, "windowToggleMaximize", controller.ToggleMaximize)
	mustBind(w, "windowStartDrag", controller.StartDrag)
	mustBind(w, "loadAppSettings", func() (appstate.Settings, error) {
		return appstate.Load()
	})
	mustBind(w, "saveAppSettings", func(settings appstate.Settings) error {
		return appstate.Save(settings)
	})

	w.Navigate(serverURL)
	w.Run()
}

func mustBind(w webview.WebView, name string, fn interface{}) {
	if err := w.Bind(name, fn); err != nil {
		panic(fmt.Errorf("bind %s: %w", name, err))
	}
}

func startStaticServer(dist fs.FS) (string, func(), error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}

	fileServer := http.FileServer(http.FS(dist))
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "" || req.URL.Path == "/" {
			serveIndex(rw, dist)
			return
		}
		fileServer.ServeHTTP(rw, req)
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("asset server stopped: %v", err)
		}
	}()

	return fmt.Sprintf("http://%s/", listener.Addr().String()), func() {
		_ = srv.Close()
	}, nil
}

func serveIndex(rw http.ResponseWriter, dist fs.FS) {
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	content, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		http.Error(rw, "read index.html failed", http.StatusInternalServerError)
		return
	}
	_, _ = rw.Write(content)
}

func buildInitScript(goos string) string {
	emptySettingsJSON, err := json.Marshal(appstate.Settings{})
	if err != nil {
		panic(fmt.Errorf("marshal default settings: %w", err))
	}

	return fmt.Sprintf(`
(() => {
  window.__RATEL_DESKTOP__ = true;
  window.__RATEL_PLATFORM__ = %q;
  window.__RATEL_DEFAULT_SETTINGS__ = %s;
  window.ratelWindow = {
    close: () => window.windowClose && window.windowClose(),
    minimize: () => window.windowMinimize && window.windowMinimize(),
    toggleMaximize: () => window.windowToggleMaximize && window.windowToggleMaximize(),
    startDrag: () => window.windowStartDrag && window.windowStartDrag(),
  };
})();
`, goos, string(emptySettingsJSON))
}
