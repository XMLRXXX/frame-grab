package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 内置的 ffmpeg 静态版，用来解浏览器不认识的封装和编码（MKV / AVI / HEVC / ProRes …）。
// 没打进 exe 时 bin 里只有一个占位说明，程序会明确告诉用户安装包不完整。
//
//go:embed bin
var binFS embed.FS

const ffmpegBuild = "7.1"

var (
	ffOnce sync.Once
	ffPath string
	ffErr  error
	ffSem  = make(chan struct{}, 3) // 同时最多 3 个 ffmpeg，别把老机器拖死
)

// ensureFFmpeg 第一次用到时把内置 ffmpeg 释放到数据目录，之后直接复用
func ensureFFmpeg() (string, error) {
	ffOnce.Do(func() {
		data, err := binFS.ReadFile("bin/ffmpeg.exe")
		if err != nil || len(data) < 1<<20 {
			ffErr = errors.New("安装包不完整：没有内置 ffmpeg，请重新下载完整版")
			return
		}
		d := dataDir()
		if d == "" {
			ffErr = errors.New("找不到可写的缓存目录")
			return
		}
		dst := filepath.Join(d, "ffmpeg-"+ffmpegBuild+".exe")
		if st, err := os.Stat(dst); err == nil && st.Size() == int64(len(data)) {
			ffPath = dst
			return
		}
		tmp := dst + ".tmp"
		if err := os.WriteFile(tmp, data, 0o755); err != nil {
			ffErr = fmt.Errorf("释放解码器失败（可能被杀软拦了）：%w", err)
			return
		}
		_ = os.Remove(dst)
		if err := os.Rename(tmp, dst); err != nil {
			ffErr = fmt.Errorf("释放解码器失败：%w", err)
			return
		}
		ffPath = dst
	})
	return ffPath, ffErr
}

// ffmpegReady 只查有没有内置文件，不释放，用来给界面显示状态
func ffmpegReady() bool {
	b, err := binFS.ReadFile("bin/ffmpeg.exe")
	return err == nil && len(b) > 1<<20
}

var (
	reDur    = regexp.MustCompile(`Duration:\s*(\d+):(\d+):(\d+(?:\.\d+)?)`)
	reVideo  = regexp.MustCompile(`Stream #\d+:\d+.*?: Video:\s*([A-Za-z0-9_]+)`)
	reSize   = regexp.MustCompile(`,\s*(\d{2,5})x(\d{2,5})[,\s\[]`)
	reFPS    = regexp.MustCompile(`([\d.]+)\s*fps`)
	reRotate = regexp.MustCompile(`rotate\s*:\s*(-?\d+)`)
)

type mediaInfo struct {
	OK       bool    `json:"ok"`
	Err      string  `json:"err,omitempty"`
	Width    int     `json:"w"`
	Height   int     `json:"h"`
	Duration float64 `json:"duration"`
	FPS      float64 `json:"fps"`
	Codec    string  `json:"codec"`
	Rotate   int     `json:"rotate"`
}

// probeMedia 解析 `ffmpeg -i` 的输出，拿到时长、分辨率、帧率、编码
func probeMedia(path string) mediaInfo {
	exe, err := ensureFFmpeg()
	if err != nil {
		return mediaInfo{Err: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-hide_banner", "-nostdin", "-i", path)
	hideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	_ = cmd.Run() // 不带输出参数时 ffmpeg 一定返回非 0，正常现象

	out := stderr.String()
	info := mediaInfo{}
	if m := reDur.FindStringSubmatch(out); m != nil {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		sec, _ := strconv.ParseFloat(m[3], 64)
		info.Duration = float64(h*3600+mi*60) + sec
	}
	if m := reVideo.FindStringSubmatch(out); m != nil {
		info.Codec = strings.ToLower(m[1])
	}
	if m := reSize.FindStringSubmatch(out); m != nil {
		info.Width, _ = strconv.Atoi(m[1])
		info.Height, _ = strconv.Atoi(m[2])
	}
	if m := reFPS.FindStringSubmatch(out); m != nil {
		info.FPS, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reRotate.FindStringSubmatch(out); m != nil {
		r, _ := strconv.Atoi(m[1])
		info.Rotate = r
		if r%180 != 0 && info.Width > 0 { // 竖屏视频：ffmpeg 会自动转正，显示尺寸要对调
			info.Width, info.Height = info.Height, info.Width
		}
	}
	if info.Duration <= 0 || info.Width <= 0 {
		info.Err = "这个文件 ffmpeg 也读不出画面，可能是纯音频或文件损坏"
		return info
	}
	info.OK = true
	return info
}

// frameJPEG 取某一时刻的一帧，返回 JPEG
func frameJPEG(path string, t float64, maxW int) ([]byte, error) {
	return frameImage(path, t, maxW, "jpg")
}

// frameImage 取某一时刻的一帧，按 fmt 输出 jpg / png / webp
func frameImage(path string, t float64, maxW int, format string) ([]byte, error) {
	exe, err := ensureFFmpeg()
	if err != nil {
		return nil, err
	}
	if maxW <= 0 || maxW > 4096 {
		maxW = 1920
	}
	ffSem <- struct{}{}
	defer func() { <-ffSem }()

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	vf := fmt.Sprintf("scale=w='min(%d,iw)':h=-2", maxW)
	enc := []string{"-vcodec", "mjpeg", "-q:v", "3"}
	switch format {
	case "png":
		enc = []string{"-vcodec", "png"}
	case "webp":
		enc = []string{"-vcodec", "libwebp", "-lossless", "0", "-q:v", "90", "-compression_level", "4"}
	}
	args := []string{
		"-hide_banner", "-loglevel", "error", "-nostdin",
		"-ss", strconv.FormatFloat(t, 'f', 3, 64),
		"-i", path,
		"-frames:v", "1", "-an", "-sn",
		"-vf", vf,
		"-f", "image2pipe",
	}
	args = append(args, enc...)
	args = append(args, "pipe:1")
	cmd := exec.CommandContext(ctx, exe, args...)
	hideWindow(cmd)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	if out.Len() < 100 {
		return nil, errors.New("这一帧取不出来，可能超出了视频时长")
	}
	return out.Bytes(), nil
}
