//go:build windows

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"tinytools/frame-grab/internal/ffmpeg"
)

// buildSheet 一次 ffmpeg 调用把整段视频抽成 10x6 的缩略图拼图，
// 拖动时间轴时按格子取图，做到零延迟。
func buildSheet(path string, info ffmpeg.Info) *bitmap {
	exe, err := ffmpeg.Ensure()
	if err != nil || info.Duration <= 0 {
		return nil
	}
	cols, rows := 10, 6
	fps := float64(cols*rows) / info.Duration
	if fps > 8 {
		fps = 8
	}
	tmp := filepath.Join(dataDir(), "sheet.jpg")
	_ = os.Remove(tmp)

	vf := "fps=" + strconv.FormatFloat(fps, 'f', 4, 64) + ",scale=240:-2,tile=" +
		strconv.Itoa(cols) + "x" + strconv.Itoa(rows)
	cmd := exec.Command(exe, "-hide_banner", "-loglevel", "error", "-nostdin",
		"-i", path, "-vf", vf, "-frames:v", "1", "-q:v", "4", "-y", tmp)
	ffmpeg.HideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return nil
	}
	raw, err := os.ReadFile(tmp)
	if err != nil {
		return nil
	}
	_ = os.Remove(tmp)
	return decodeToBitmap(raw)
}

// sheetCell 从拼图里取第 i 格，画到舞台区域
func (a *App) drawSheetCell(g *gfx, st rect, frac float64) bool {
	if a.sheet == nil || a.sheet.W <= 0 || a.sheet.H <= 0 {
		return false
	}
	cols, rows := int32(10), int32(6)
	cw := a.sheet.W / cols
	ch := a.sheet.H / rows
	i := int32(frac * float64(cols*rows))
	if i >= cols*rows {
		i = cols*rows - 1
	}
	if i < 0 {
		i = 0
	}
	cx := (i % cols) * cw
	cy := (i / cols) * ch

	bw, bh := float64(st.w()), float64(st.h())
	sc := bw / float64(cw)
	if float64(ch)*sc > bh {
		sc = bh / float64(ch)
	}
	dw := int32(float64(cw) * sc)
	dh := int32(float64(ch) * sc)
	dx := st.Left + (st.w()-dw)/2
	dy := st.Top + (st.h()-dh)/2
	a.sheet.blitPart(g.hdc, cx, cy, cw, ch, g.px(dx), g.px(dy), g.px(dw), g.px(dh))
	return true
}
// loadSync 同步打开视频并取首帧，只给 --shot 验证模式用
func (a *App) loadSync(path string) {
	info := ffmpeg.Probe(path)
	if !info.OK {
		logf("loadSync probe failed: %s", info.Err)
		return
	}
	a.path = path
	a.name = filepath.Base(path)
	a.info = info
	a.ready = true
	a.curAt = info.Duration * 0.35
	raw, err := ffmpeg.Frame(path, a.curAt, 1280, "jpg")
	if err == nil {
		a.curBmp = decodeToBitmap(raw)
	}
	// 造三张样例帧，方便一次看清网格与勾选状态
	for i := 0; i < 3; i++ {
		t := info.Duration * float64(i+1) / 5.0
		r2, e := ffmpeg.Frame(path, t, a.maxWValue(), a.format)
		if e != nil {
			continue
		}
		if bm := decodeToBitmap(r2); bm != nil {
			a.frames = append(a.frames, &Frame{Time: t, Num: int(t*info.FPS) + 1, Img: bm, Raw: r2, Ext: a.format, Sel: i < 2})
		}
	}
	a.seqNum = len(a.frames)
}
