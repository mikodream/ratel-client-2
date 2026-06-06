# Ratel Workbench Desktop

一个用 Go 原生 `webview` 封装的跨平台桌面应用，加载 `vue-client` 构建后的前端资源。

## 特性

- Go 宿主 + 原生 WebView，不依赖 Electron
- 直接加载 `vue-client` 的 Vite 构建产物
- 前端顶部按钮绑定原生窗口事件
- 支持 `macOS / Windows / Linux` 平台分发实现
- 提供单机批量构建脚本，优先走 `zig` 交叉编译链

## 目录

- `main.go`: 桌面入口，启动本地静态资源服务并打开 WebView
- `internal/windowctl`: 按平台实现关闭、最小化、最大化
- `scripts/build.sh`: 前端构建 + Go 桌面构建脚本

## 本地开发

先构建前端：

```bash
cd /Users/miko/project/ratel-win/vue-client
npm run build
```

再运行桌面端：

```bash
cd /Users/miko/project/ratel-win
go run .
```

## 构建

构建当前平台：

```bash
cd /Users/miko/project/ratel-win
./scripts/build.sh
```

构建可双击启动的 macOS `.app`：

```bash
./scripts/package-macos-app.sh
```

构建多个平台：

```bash
./scripts/build.sh darwin/arm64 windows/amd64 linux/amd64
```

## 交叉编译说明

- `darwin/*`: 可直接在 macOS 本机构建
- `windows/amd64`: 可在 macOS 上交叉编译，但需要完整的 WebView2 头文件集合
- `linux/amd64`: 可在 macOS 上交叉编译，但需要目标侧 `gtk+-3.0` 和 `webkit2gtk-4.0` 开发依赖

### 当前脚本能力

`scripts/build.sh` 已经处理了这些稳定性问题：

- 自动先构建 `vue-client`
- `Go` 构建缓存固定到项目内 `.gocache`
- `zig` 缓存固定到项目内 `.zig-cache`
- 支持一条命令批量构建多个目标

### 现实限制

这个项目使用的是原生 `webview`，因此跨平台构建不仅需要 Go 交叉编译器，还需要目标平台的原生头文件和链接依赖。

- Windows 目标依赖 `WebView2.h` 继续包含的额外 Windows 头文件
- Linux 目标依赖 `gtk+-3.0`、`webkit2gtk-4.0` 的 `pkg-config` 元数据和开发库

所以“在一台 macOS 机器稳定构建 Windows/Linux 可执行文件”是可以做的，但推荐这样做：

- Windows：在 macOS 上用 `zig` 交叉编译，并补齐完整 WebView2 / Windows 头文件
- Linux：用容器或 CI 中的 Linux 构建环境产出，避免本机手配 GTK/WebKit 交叉依赖

### 推荐方案

如果你想要长期稳定的一键多平台出包，推荐把构建拆成：

- 本机产出 `darwin`
- 本机或 CI 产出 `windows`
- Linux 容器或 CI 产出 `linux`

这样最终依然可以通过同一套仓库脚本和同一条流水线统一生成多个平台二进制，只是底层构建环境按目标平台切分，会比强行全靠一台裸 mac 更稳定。
