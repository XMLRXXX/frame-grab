package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed web
var assets embed.FS

// appTitle / appID 由构建脚本替换
const (
	appTitle = "FrameGrab 视频抽帧"
	appID    = "FrameGrab"
)

// version 由 -ldflags "-X main.version=1.5.0" 注入
var version = "dev"

var lastHit atomic.Int64

func main() {
	runtime.LockOSThread()

	for _, a := range os.Args[1:] {
		switch a {
		case "--version", "-v":
			fmt.Println(appTitle + " v" + version)
			return
		case "--clean":
			if err := cleanData(); err != nil {
				fmt.Println("清理失败，可能还有窗口开着：", err)
			} else {
				fmt.Println("缓存和日志已清理：", dataDir())
			}
			return
		}
	}

	// 已经开着一个了，就把那个窗口叫到前面来
	if !singleInstance() {
		if !activateExisting() {
			messageBox(appTitle, "已经有一个窗口在运行了，看任务栏。")
		}
		return
	}

	defer func() {
		if r := recover(); r != nil {
			logf("main panic: %v", r)
			messageBox(appTitle, "启动失败，日志已写到：\n"+logPath())
		}
	}()

	sub, err := fs.Sub(assets, "web")
	if err != nil {
		messageBox(appTitle, "内置页面读不出来："+err.Error())
		return
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		messageBox(appTitle, "本机端口起不来，可能被安全软件拦了。")
		return
	}
	port := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)

	lastHit.Store(time.Now().UnixNano())
	static := http.FileServer(http.FS(sub))

	mux := http.NewServeMux()
	mux.HandleFunc("/__api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"version":  version,
			"webview2": webview2Version(),
			"dataDir":  dataDir(),
			"log":      logPath(),
			"arch":     runtime.GOARCH,
			"go":       runtime.Version(),
			"os":       runtime.GOOS,
		})
	})
	mux.HandleFunc("/__api/open", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Target string `json:"target"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req)
		openPath(req.Target)
		w.WriteHeader(http.StatusNoContent)
	})
	// 用系统对话框选文件：拖进来的文件拿不到完整路径，内置 ffmpeg 需要路径
	mux.HandleFunc("/__api/pick", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{"path": pickFile()})
	})
	// 多选：一次挑一批视频排进队列
	mux.HandleFunc("/__api/pickmulti", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		paths := pickFiles()
		if paths == nil {
			paths = []string{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"paths": paths})
	})
	// 把本地文件交给网页里的 <video>，支持 Range，能拖进度
	mux.HandleFunc("/media", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("p")
		if p == "" {
			http.Error(w, "missing p", http.StatusBadRequest)
			return
		}
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, p)
	})
	// 探一下时长 / 分辨率 / 编码，决定要不要走内置 ffmpeg
	mux.HandleFunc("/__api/probe", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Path string `json:"path"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(probeMedia(req.Path))
	})
	// 取某一秒的一帧（JPEG），给不支持的文件用
	mux.HandleFunc("/__api/frame", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("p")
		ts := r.URL.Query().Get("t")
		ws := r.URL.Query().Get("w")
		if p == "" {
			http.Error(w, "missing p", http.StatusBadRequest)
			return
		}
		t, _ := strconv.ParseFloat(ts, 64)
		wpx, _ := strconv.Atoi(ws)
		format := strings.ToLower(r.URL.Query().Get("fmt"))
		if format != "png" && format != "webp" {
			format = "jpg"
		}
		b, err := frameImage(p, t, wpx, format)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		ct := "image/jpeg"
		if format == "png" {
			ct = "image/png"
		} else if format == "webp" {
			ct = "image/webp"
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		lastHit.Store(time.Now().UnixNano())
		w.Header().Set("Cache-Control", "no-store")
		static.ServeHTTP(w, r)
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()

	if !waitReady(port, 3*time.Second) {
		messageBox(appTitle, "本机服务没起来，可能被杀毒软件拦了。")
		return
	}

	logf("=== start v%s, args=%v", version, os.Args)
	logf("listen ok port=%d", port)
	runUI(url)

	_ = srv.Close()
	os.Exit(0)
}

func waitReady(port int, d time.Duration) bool {
	deadline := time.Now().Add(d)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for time.Now().Before(deadline) {
		if c, err := net.DialTimeout("tcp", addr, 120*time.Millisecond); err == nil {
			_ = c.Close()
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// idleFor 距离上一次页面请求过了多久
func idleFor() time.Duration {
	return time.Since(time.Unix(0, lastHit.Load()))
}

// cleanData 删掉缓存目录和日志，给一个干净的卸载后状态
func cleanData() error {
	d := dataDir()
	if !strings.Contains(d, "TinyTools") {
		return fmt.Errorf("路径不对：%s", d)
	}
	return os.RemoveAll(d)
}

// openPath 打开数据目录，或者定位日志文件
func openPath(target string) {
	switch target {
	case "data":
		_ = exec.Command("explorer.exe", dataDir()).Start()
	case "log":
		_ = exec.Command("explorer.exe", "/select,"+logPath()).Start()
	}
}
