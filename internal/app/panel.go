//go:build windows

package app

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
)

// drawPanel 右栏：取帧参数 + 输出设置
func (a *App) drawPanel(g *gfx, L *layout) {
	p := L.right
	// 高度按内容收，最多到底
	ph := int32(756)
	if p.Top+ph > L.lh-10 {
		ph = L.lh - 10 - p.Top
	}
	g.roundRect(p.Left, p.Top, p.w(), ph, cardRad, colSurface, colLine, 1)

	x0 := p.Left + 22
	w := p.w() - 44
	y := p.Top + 22

	// 标题 1
	g.fill(x0, y+3, 3, 13, colAccent)
	g.text("提取多帧", x0+10, y, w-10, 20, 15, 700, colText, 0)
	y += 30

	// 取帧方式
	a.panelLabel(g, "取帧方式", x0, y, w)
	y += 20

	modes := []struct{ id, label string }{
		{"sec", "每 N 秒"},
		{"frame", "每 N 帧"},
		{"time", "指定时间"},
		{"uniform", "均匀间隔"},
		{"key", "关键帧"},
	}
	var cx int32 = x0
	for _, m := range modes {
		cw := g.textW(m.label, 12, 500) + 28
		if cx > x0 && cx+cw > x0+w {
			cx = x0
			y += 34
		}
		a.chip(g, "mode:"+m.id, m.label, cx, y, cw, a.mode == m.id)
		cx += cw + 7
	}
	y += 34 + 4

	// 快捷秒数（仅每 N 秒）
	if a.mode == "sec" {
		quicks := []string{"0.5", "1", "2", "5"}
		var qx int32 = x0
		for _, q := range quicks {
			label := q
			if !strings.Contains(q, ".") {
				label = q + " 秒"
			} else {
				label = q + " 秒"
			}
			qw := g.textW(label, 12, 500) + 24
			a.chip(g, "quick:"+q, label, qx, y, qw, a.modeVal == q)
			qx += qw + 7
		}
		y += 34 + 4
	}

	// 输入框 / 关键帧状态
	if a.mode == "key" {
		a.keyBox(g, x0, y, w)
		y += 46 + 12
	} else {
		// 输入框
		switch a.mode {
		case "sec":
			a.panelLabel(g, "帧间隔秒数", x0, y, w)
		case "frame":
			a.panelLabel(g, "帧间隔数", x0, y, w)
		case "time":
			a.panelLabel(g, "时间点（逗号分隔，单位秒）", x0, y, w)
		case "uniform":
			a.panelLabel(g, "均分张数", x0, y, w)
		}
		y += 20
		val := a.inputText()
		in := rect{x0, y, x0 + w, y + inputH}
		a.addHit("input", in, 2)
		bord := uint32(colLine)
		if a.focus == "input" {
			bord = uint32(colAccent)
		}
		g.roundRect(in.Left, in.Top, in.w(), in.h(), smallRad, colCard, bord, 1)
		txt := val
		if a.focus == "input" && int64(nowMs()/500)%2 == 0 {
			txt += "|"
		}
		g.text(txt, in.Left+11, in.Top, in.w()-22, in.h(), 13, 500, colText, 0)
		if val == "" {
			g.text(a.inputPlaceholder(), in.Left+11, in.Top, in.w()-22, in.h(), 13, 500, 0x00544a3f, 0)
		}
		y += inputH + 12
	}

	// 时间区间
	a.rangeBlock(g, x0, y, w)
	y += 78

	// 预计
	if a.ready {
		n := len(a.currentPlan())
		est := rect{x0, y, x0 + w, y + 42}
		g.roundRect(est.Left, est.Top, est.w(), est.h(), 8, colSurface2, colLine, 1)
		pre := "将添加 "
		mtw := g.textW(pre, 12, 500)
		ntw := g.textW(strconv.Itoa(n), 12, 700)
		stw := g.textW(" 帧到网格", 12, 500)
		sx := est.Left + (est.w()-mtw-ntw-stw)/2
		g.text(pre, sx, est.Top, mtw+4, est.h(), 12, 500, colMuted, 0)
		g.text(strconv.Itoa(n), sx+mtw, est.Top, ntw+4, est.h(), 12, 700, colAccent, 0)
		g.text(" 帧到网格", sx+mtw+ntw, est.Top, stw+6, est.h(), 12, 500, colMuted, 0)
		y += 42 + 12
	}

	// 批量按钮：抽帧中同一位置就是「取消」，所以任何时候都要挂命中区
	b := rect{x0, y, x0 + w, y + 44}
	if a.ready {
		a.addHit("batch", b, 1)
	}
	bg := uint32(colAccent)
	tc := uint32(colInk)
	if !a.ready {
		bg = uint32(0x002c2219)
		tc = uint32(0x00645447)
	}
	if a.busy == "batch" {
		bg = uint32(0x00713e30)
		tc = uint32(colWhite)
	}
	g.roundRect(b.Left, b.Top, b.w(), b.h(), btnRad, bg, 0, 0)
	label := "+ 批量添加帧"
	if a.busy == "batch" {
		label = "取消（正在抽帧）"
		if a.stopping {
			label = "正在停止…"
		}
	}
	g.text(label, b.Left, b.Top, b.w(), b.h(), 14, 700, tc, 1)
	y += 44

	// 进度
	if a.busy == "batch" && a.progMax > 0 {
		y += 8
		a.progressBar(g, x0, y, w)
		y += 24
	}

	y += 12
	g.hline(x0, y, w, colLine)
	y += 18

	// 输出设置
	g.fill(x0, y+3, 3, 13, colAccent)
	g.text("输出设置", x0+10, y, w-10, 20, 15, 700, colText, 0)
	y += 30

	a.panelLabel(g, "格式", x0, y, w)
	y += 20
	fmts := []struct{ id, label string }{{"png", "PNG"}, {"jpg", "JPG"}, {"webp", "WebP"}}
	var fx int32 = x0
	for _, f := range fmts {
		fw := g.textW(f.label, 12, 500) + 26
		a.chip(g, "fmt:"+f.id, f.label, fx, y, fw, a.format == f.id)
		fx += fw + 7
	}
	y += 34 + 4

	a.panelLabel(g, "尺寸", x0, y, w)
	y += 20
	sizes := []string{"原始", "≤1920", "≤1280"}
	var sxx int32 = x0
	for i, s := range sizes {
		sw := g.textW(s, 12, 500) + 24
		a.chip(g, "size:"+strconv.Itoa(i), s, sxx, y, sw, a.sizeSel == i)
		sxx += sw + 7
	}
	y += 34 + 4

	a.panelLabel(g, "假设视频帧率", x0, y, w)
	y += 20
	fpss := []string{"30", "60", "24", "25"}
	var pxx int32 = x0
	for i, f := range fpss {
		fw := g.textW(f, 12, 500) + 24
		a.chip(g, "fps:"+strconv.Itoa(i), f, pxx, y, fw, a.fpsSel == i)
		pxx += fw + 7
	}
	y += 34

	// 导出目录提示：直接落到视频同目录下的 xxx_frames
	if a.ready {
		tip := fmt.Sprintf("导出到 %s_frames\\", fileBase(a.name))
		g.text(tip, x0, y-4, w, 18, 11, 500, 0x00544a3f, 0)
	}

	// 底部状态
	if y+40 < p.Top+ph {
		yy := p.Top + ph - 34
		g.hline(x0, yy-10, w, colLine)
		state := "内置 ffmpeg 就绪"
		c := uint32(colGreen)
		if !a.ffReady {
			state = "内置 ffmpeg 缺失"
			c = uint32(colDanger)
		}
		g.circle(x0+3, yy+9, 3, c)
		g.text(state, x0+12, yy, w-40, 20, 11, 500, colMuted, 0)
		g.text("v"+appVersion, x0+w-50, yy, 50, 20, 11, 500, 0x004a3f35, 2)
	}
}

func (a *App) panelLabel(g *gfx, s string, x, y, w int32) {
	g.text(s, x, y, w, 18, 11, 700, 0x00ad9682, 0)
}

func (a *App) chip(g *gfx, id, label string, x, y, w int32, active bool) {
	r := rect{x, y, x + w, y + chipH}
	a.addHit(id, r, 1)
	bg := uint32(colBtnBg)
	bord := uint32(colLine)
	tc := uint32(0x00c8b6a8)
	if active {
		bg = uint32(0x00463116)
		bord = uint32(colAccent)
		tc = uint32(0x00fff38f)
	} else if a.hover == id {
		bord = uint32(0x006e5533)
		tc = uint32(0x00f5e7db)
	}
	g.roundRect(r.Left, r.Top, r.w(), r.h(), smallRad, bg, bord, 1)
	g.text(label, r.Left, r.Top, r.w(), r.h(), 12, boolWeight(active), tc, 1)
}

func boolWeight(b bool) int32 {
	if b {
		return 700
	}
	return 500
}

func (a *App) progressBar(g *gfx, x, y, w int32) {
	g.roundRect(x, y, w, 6, 3, 0x0032241a, 0, 0)
	if a.progMax <= 0 {
		return
	}
	f := float64(a.progCur) / float64(a.progMax)
	if f > 1 {
		f = 1
	}
	pw := int32(float64(w) * f)
	if pw > 0 {
		g.roundRect(x, y, pw, 6, 3, colAccent, 0, 0)
	}
	txt := fmt.Sprintf("%d / %d", a.progCur, a.progMax)
	g.text(txt, x, y+8, w, 16, 11, 500, colMuted, 1)
}

/* ---------------- 输入框文本 ---------------- */

func (a *App) inputText() string {
	switch a.mode {
	case "sec", "frame", "uniform":
		return a.modeVal
	default:
		return a.timeText
	}
}

func (a *App) setInputText(s string) {
	switch a.mode {
	case "sec", "frame", "uniform":
		a.modeVal = s
	default:
		a.timeText = s
	}
}

func (a *App) inputPlaceholder() string {
	switch a.mode {
	case "sec":
		return "例如 1"
	case "frame":
		return "例如 30"
	case "uniform":
		return "例如 10"
	default:
		return "例如 1, 3, 5"
	}
}

func (a *App) modeValue() float64 {
	switch a.mode {
	case "sec", "frame", "uniform":
		v, err := strconv.ParseFloat(strings.TrimSpace(a.modeVal), 64)
		if err != nil {
			return 0
		}
		return v
	default:
		return 0
	}
}

func (a *App) fpsValue() float64 {
	switch a.fpsSel {
	case 1:
		return 60
	case 2:
		return 24
	case 3:
		return 25
	default:
		return 30
	}
}

func (a *App) maxWValue() int {
	switch a.sizeSel {
	case 0:
		return 4096
	case 1:
		return 1920
	default:
		return 1280
	}
}

func (a *App) currentPlan() []float64 {
	if !a.ready {
		return nil
	}
	dur := a.info.Duration
	fps := a.info.FPS
	if fps <= 0 {
		fps = a.fpsValue()
	}
	var pts []float64
	if a.mode == "key" {
		a.mu.Lock()
		pts = append(pts, a.keyPts...)
		a.mu.Unlock()
	} else {
		pts = planFor(a.mode, a.modeValue(), a.timeText, dur, fps)
	}
	if a.rangeOn() {
		kept := pts[:0]
		for _, t := range pts {
			if a.inRange(t) {
				kept = append(kept, t)
			}
		}
		pts = kept
	}
	return pts
}

// inRange 判断时间点是否落在用户设定的区间里
func (a *App) inRange(t float64) bool {
	if a.rangeIn <= 0 && a.rangeOut <= 0 {
		return true
	}
	if t < a.rangeIn-0.0005 {
		return false
	}
	if a.rangeOut > a.rangeIn && t > a.rangeOut+0.0005 {
		return false
	}
	return true
}

// rangeOn 区间是否生效
func (a *App) rangeOn() bool {
	return a.rangeIn > 0 || a.rangeOut > 0
}

func (a *App) batchRunning() bool { return a.busy == "batch" }
// keyBox 关键帧模式的扫描状态卡
func (a *App) keyBox(g *gfx, x, y, w int32) {
	st := rect{x, y, x + w, y + 46}
	g.roundRect(st.Left, st.Top, st.w(), st.h(), 8, colSurface2, colLine, 1)

	a.mu.Lock()
	nk := len(a.keyPts)
	kerr := a.keyErr
	a.mu.Unlock()
	busy := atomic.LoadInt32(&a.keyBusy) == 1

	line1, line2 := "", ""
	var c1 uint32 = colText
	switch {
	case !a.ready:
		line1, line2 = "先选一个视频", "选完点这里开始扫关键帧"
	case busy:
		line1, line2 = "正在扫关键帧…", "只解 I 帧，比全片解码快很多"
		c1 = colAccent
	case kerr != "":
		line1, line2 = "扫不出关键帧", "这个文件可能没有索引，换全片解码试试"
	case nk > 0:
		line1 = fmt.Sprintf("关键帧 %d 个", nk)
		gap := 0.0
		if nk > 0 && a.info.Duration > 0 {
			gap = a.info.Duration / float64(nk)
		}
		line2 = fmt.Sprintf("平均间隔 %.2f 秒 · 只抽 I 帧", gap)
	default:
		line1, line2 = "还没扫描", "点一下这个模式就开始扫"
	}
	g.text(line1, st.Left+12, st.Top+6, st.w()-24, 18, 13, 700, c1, 0)
	g.text(line2, st.Left+12, st.Top+25, st.w()-24, 16, 11, 500, colMuted, 0)
}

// rangeBlock 时间区间：IN / OUT 取当前画面时间
func (a *App) rangeBlock(g *gfx, x, y, w int32) {
	a.panelLabel(g, "时间区间", x, y, w-52)
	if a.rangeOn() {
		lw := g.textW("清空", 11, 500)
		rx := x + w - lw - 4
		a.addHit("range:clear", rect{rx - 6, y - 4, x + w, y + 18}, 1)
		g.text("清空", rx, y, lw+8, 18, 11, 500, colMuted, 0)
	}
	y += 20
	bw := (w - 8) / 2
	a.rangeBtn(g, "range:in", "IN", a.rangeIn, x, y, bw)
	a.rangeBtn(g, "range:out", "OUT", a.rangeOut, x+bw+8, y, w-bw-8)
	y += 32

	hint := "点 IN / OUT 取当前画面时间"
	hintC := uint32(colMuted)
	if a.rangeOn() {
		if a.rangeOut > a.rangeIn {
			hint = fmt.Sprintf("只在 %.2fs – %.2fs 之间抽", a.rangeIn, a.rangeOut)
		} else {
			hint = fmt.Sprintf("从 %.2fs 抽到结尾", a.rangeIn)
		}
		hintC = colAccent
	}
	g.text(hint, x, y+2, w, 16, 11, 500, hintC, 0)
}

func (a *App) rangeBtn(g *gfx, id, tag string, v float64, x, y, w int32) {
	on := v > 0
	bord := uint32(colLine)
	if on {
		bord = uint32(colAccent)
	}
	r := rect{x, y, x + w, y + 30}
	a.addHit(id, r, 1)
	g.roundRect(r.Left, r.Top, r.w(), r.h(), 8, colSurface2, bord, 1)
	lw := g.textW(tag, 11, 700)
	g.text(tag, r.Left+9, r.Top, lw+4, r.h(), 11, 700, colMuted, 0)
	val := "--:--.---"
	if on {
		val = fmtTime(v)
	}
	g.text(val, r.Left+9+lw+6, r.Top, r.w()-18-lw-6, r.h(), 12, 600, colText, 0)
}
