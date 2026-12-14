//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var pGetOpenFileNameW = syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW")
var pGetForegroundWindow = syscall.NewLazyDLL("user32.dll").NewProc("GetForegroundWindow")

type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        unsafe.Pointer
	dwReserved        uint32
	flagsEx           uint32
}

// multiSz 把 "a|b|c" 转成 Windows 要的双 NUL 结尾宽字符串
func multiSz(s string) *uint16 {
	out := make([]uint16, 0, len(s)+2)
	for _, r := range s {
		if r == '|' {
			out = append(out, 0)
			continue
		}
		out = append(out, uint16(r))
	}
	out = append(out, 0, 0)
	return &out[0]
}

// pickFile 弹系统「打开文件」对话框，返回完整路径；取消返回空
func pickFile() string {
	const (
		ofnExplorer      = 0x00080000
		ofnFileMustExist = 0x00001000
		ofnPathMustExist = 0x00000800
		ofnNoChangeDir   = 0x00000008
	)
	filter := multiSz("视频文件 (*.mp4;*.mkv;*.mov;*.avi;*.wmv;*.flv;*.ts;*.m2ts;*.m4v;*.webm;*.mpg;*.mpeg;*.rmvb)|*.mp4;*.mkv;*.mov;*.avi;*.wmv;*.flv;*.ts;*.m2ts;*.m4v;*.webm;*.mpg;*.mpeg;*.rmvb|所有文件 (*.*)|*.*|")
	title := syscall.StringToUTF16Ptr("选择视频")
	def := syscall.StringToUTF16Ptr("mp4")

	buf := make([]uint16, 32768)
	hwnd, _, _ := pGetForegroundWindow.Call()

	ofn := openFileNameW{
		hwndOwner:   hwnd,
		lpstrFilter: filter,
		nFilterIndex: 1,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  title,
		flags:       ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir,
		lpstrDefExt: def,
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))

	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
