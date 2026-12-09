# webview_go

[![GoDoc](https://godoc.org/github.com/webview/webview_go?status.svg)](https://godoc.org/github.com/webview/webview_go)
[![Go Report Card](https://goreportcard.com/badge/github.com/webview/webview_go)](https://goreportcard.com/report/github.com/webview/webview_go)

Go language binding for the [webview library][webview].

> [!NOTE]
> Versions <= 0.1.1 are available in the [old repository][webview].

> [!NOTE]
> Aint Desktop vendors this module (`third_party/webview_go`) with local patches:
>
> * `SetIcon(images ...[]byte)` on the `WebView` interface, which sets the native
>   window icon — the icon window managers and taskbars show in the window list
>   and, where the platform draws one, in the window title bar. It takes PNG
>   images at several sizes on the GTK backend (`icon_gtk.go`, applied with
>   `gtk_window_set_icon_list` so panels draw the exact size they need) and a
>   single ICO resource on the Win32 backend (`icon_windows.go`, which feeds
>   `WM_SETICON` a title-bar and a taskbar image); the Cocoa backend ignores it
>   (`icon_darwin.go`).

### Getting Started

See [Go package documentation][go-docs] for the Go API documentation, or simply read the source code.

Start with creating a new directory structure for your project.

```sh
mkdir my-project && cd my-project
```

Create a new Go module.

```sh
go mod init example.com/app
```

Save one of the example programs into your project directory.

```sh
curl -sSLo main.go "https://raw.githubusercontent.com/webview/webview_go/master/examples/basic/main.go"
```

Install dependencies.

```sh
go get github.com/webview/webview_go
```

Build the example. On Windows, add `-ldflags="-H windowsgui"` to the command line.

```sh
go build
```

### Notes

Calling `Eval()` or `Dispatch()` before `Run()` does not work because the webview instance has only been configured and not yet started.

[go-docs]: https://pkg.go.dev/github.com/webview/webview_go
[webview]: https://github.com/webview/webview
