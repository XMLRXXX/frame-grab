//go:build windows

package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	ofnAllowMulti = 0x00000200
	ofnExplorer   = 0x00080000
	ofnFileMust   = 0x00001000
	ofnPathMust   = 0x00000800
	ofnNoChange   = 0x00000008
	bifReturnOnly = 0x00000001
	bifNewDialog  = 0x00000010

	bffmInitialized  = 1
	bffmSetSelection = 0x0467 // WM_USER + 103：BFFM_SETSELECTIONW
)

// browseCallback 在文件夹对话框刚建好时把初始目录选中（wParam=TRUE 表示传的是路径字符串）
var browseCallback = syscall.NewCallback(func(hwnd, umsg, lp, data uintptr) uintptr {
	if umsg == bffmInitialized && data != 0 {
		pSendMessageW.Call(hwnd, bffmSetSelection, 1, data)
	}
	return 0
})

// pickVideo 弹选择文件框。multi=true 时支持多选并加入队列。
func (a *App) pickVideo(multi bool) {
	if a.picking {
		// 系统文件框是模态的，它跑自己的消息循环；手抖双击或连点会在这里重入，
		// 第二次调用拿不到对话框句柄，表现出来就是"点了没反应"。
		return
	}
	a.picking = true
	defer func() { a.picking = false }()

	buf := make([]uint16, 64*1024)
	flags := uint32(ofnExplorer | ofnFileMust | ofnPathMust | ofnNoChange)
	if multi {
		flags |= ofnAllowMulti
	}
	ofn := openFileName{
		Owner:     a.hwnd,
		Filter:    utf16p("视频文件\x00*.mp4;*.mov;*.mkv;*.avi;*.webm;*.flv;*.wmv;*.m4v;*.ts;*.mts\x00所有文件\x00*.*\x00\x00"),
		File:      &buf[0],
		MaxFile:   uint32(len(buf)),
		InitialDir: utf16p(""),
		Title:     utf16p("选择视频"),
		Flags:     flags,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return
	}
	paths := parseMulti(&buf[0])
	if len(paths) == 0 {
		return
	}
	if multi || len(paths) > 1 {
		a.addToQueue(paths)
		if !a.ready {
			a.openVideo(paths[0])
		}
		return
	}
	a.openVideo(paths[0])
}

// parseMulti 解析 OPENFILENAME 的多选结果：目录\0文件1\0文件2\0\0
func parseMulti(p *uint16) []string {
	// 按 \0 拆分
	var parts []string
	start := 0
	buf := (*[1 << 20]uint16)(unsafe.Pointer(p))
	for i := 0; i < 1<<20; i++ {
		if buf[i] == 0 {
			if i == start {
				break
			}
			parts = append(parts, string(utf16Slice(buf[start:i])))
			start = i + 1
		}
	}
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return []string{parts[0]}
	}
	dir := parts[0]
	var out []string
	for _, f := range parts[1:] {
		out = append(out, filepath.Join(dir, f))
	}
	return out
}

func utf16Slice(s []uint16) []rune {
	var r []rune
	for _, v := range s {
		r = append(r, rune(v))
	}
	return r
}

// pickFolder 选一个文件夹。initDir 非空且存在时，对话框直接定位到那个目录。
func (a *App) pickFolder(title string, initDir string) string {
	buf := make([]uint16, 512)
	bi := browseInfo{
		Owner:       a.hwnd,
		DisplayName: &buf[0],
		Title:       utf16p(title),
		Flags:       bifReturnOnly | bifNewDialog,
	}
	var keep *uint16
	if initDir != "" {
		if fi, err := os.Stat(initDir); err == nil && fi.IsDir() {
			keep = utf16p(initDir)
			bi.Callback = browseCallback
			bi.Param = uintptr(unsafe.Pointer(keep))
		}
	}
	pidl, lastErr, _ := pSHBrowseFolder.Call(uintptr(unsafe.Pointer(&bi)))
	runtime.KeepAlive(keep)
	if pidl == 0 {
		logf("pickFolder: SHBrowseForFolder returned 0, lastErr=%d", lastErr)
		return ""
	}
	logf("pickFolder: got pidl ok")
	var pathBuf [1024]uint16
	ok, _, _ := pSHGetPathFromID.Call(pidl, uintptr(unsafe.Pointer(&pathBuf[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(pathBuf[:])
}

// onDrop 接收资源管理器拖进来的文件
func (a *App) onDrop(hdrop uintptr) {
	n, _, _ := pDragQueryFileW.Call(hdrop, 0xFFFFFFFF, 0, 0)
	count := int(n)
	var paths []string
	for i := 0; i < count; i++ {
		buf := make([]uint16, 1024)
		pDragQueryFileW.Call(hdrop, uintptr(i), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		p := syscall.UTF16ToString(buf)
		if p == "" {
			continue
		}
		if !isVideo(p) {
			continue
		}
		paths = append(paths, p)
	}
	pDragFinish.Call(hdrop)
	if len(paths) == 0 {
		a.showToast("拖进来的文件里没有视频")
		return
	}
	if len(paths) == 1 {
		a.openVideo(paths[0])
		return
	}
	a.addToQueue(paths)
	a.openVideo(paths[0])
}

func isVideo(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".mp4", ".mov", ".mkv", ".avi", ".webm", ".flv", ".wmv", ".m4v", ".ts", ".mts", ".mpg", ".mpeg", ".3gp":
		return true
	}
	return false
}