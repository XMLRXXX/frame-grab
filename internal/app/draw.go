//go:build windows

package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

// paint 双缓冲绘制整个界面
func (a *App) paint() {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))

	if a.W <= 0 || a.H <= 0 {
		return
	}
	if a.buf == nil || a.buf.W != a.W || a.buf.H != a.H {
		if a.buf != nil {
			a.buf.free()
		}
		a.buf = newBitmap(a.W, a.H)
	}
	if a.buf == nil {
		return
	}
	if a.gfx == nil || a.gfx.scale != a.scale {
		a.gfx = newGfx(a.buf.dc, a.scale)
	} else {
		a.gfx.hdc = a.buf.dc
	}
	g := a.gfx
	a.draw(g)
	a.buf.blit(hdc, 0, 0, a.W, a.H)
}

func (a *App) draw(g *gfx) {
	// 命中区每帧重建；放在 draw 而不是 layout，避免输入路径调 layout 时把 hits 清空
	a.hits = a.hits[:0]
	a.hitOY = 0
	L := a.layout()
	// 绘制用快照，避免和后台取帧 goroutine 抢同一个 slice
	a.mu.Lock()
	if len(a.frames) > 0 {
		if cap(a.snap) < len(a.frames) {
			a.snap = make([]*Frame, len(a.frames))
		}
		a.snap = a.snap[:len(a.frames)]
		copy(a.snap, a.frames)
	} else {
		a.snap = a.snap[:0]
	}
	a.mu.Unlock()

	// 底色
	g.fill(0, 0, L.lw, L.lh, colBg)
	// 顶部一层很淡的青色柔光，模拟网页的径向渐变（要够淡，否则会出色带）
	for i := int32(0); i < 48; i++ {
		t := float64(i) / 48
		c := mix(colBg, 0x00eed322, 0.055*(1-t)*(1-t))
		g.fill(0, i*5, L.lw, 5, c)
	}

	g.oy = 0
	a.drawAppbar(g, L)
	a.drawFeatures(g, L)

	// ---- 左侧（可滚动）----
	dcSave, _, _ := pSaveDC.Call(g.hdc)
	g.oy = -a.scroll
	a.hitOY = g.oy
	clipR := g.rc(padX-2, 98, L.lw-padX*2+4, L.lh-98)
	pIntersectClip.Call(g.hdc, uintptr(clipR.Left), uintptr(clipR.Top), uintptr(clipR.Right), uintptr(clipR.Bottom))
	a.drawVideoCard(g, L)
	a.drawResults(g, L)
	pRestoreDC.Call(g.hdc, dcSave)
	g.oy = 0
	a.hitOY = 0

	// ---- 右侧固定 ----
	a.drawPanel(g, L)

	a.drawToast(g, L)
}

/* ---------------- 顶栏 ---------------- */

func (a *App) drawAppbar(g *gfx, L *layout) {
	y := L.appbar.Top
	// logo 方块 26x26
	g.roundRect(padX, y+1, 26, 26, 8, colAccent, colAccent2, 1)
	// 中间画个"画框"符号
	g.rectLine(padX+7, y+8, 12, 12, colInk, 1)
	g.fill(padX+11, y+11, 4, 4, colInk)

	g.text("视频抽帧", padX+36, y, 90, 30, 16, 700, colText, 0)
	g.text("FRAMEGRAB", padX+36+74, y+2, 110, 26, 11, 700, colMuted, 0)

	// 右侧两个 pill
	label := "本地处理"
	w1 := g.textW(label, 11, 500) + 34
	ver := "v" + appVersion
	w2 := g.textW(ver, 11, 500) + 26
	x := L.lw - padX - w2
	verR := rect{x, y + 2, x + w2, y + 32}
	a.addHit("ver", verR, 0)
	g.roundRect(verR.Left, y+2, w2, 30, 15, colSurface2, colLine, 1)
	g.text(ver, verR.Left, y+2, w2, 30, 11, 500, colMuted, 1)

	x -= 8 + w1
	dotR := rect{x, y + 2, x + w1, y + 32}
	a.addHit("local", dotR, 0)
	g.roundRect(dotR.Left, y+2, w1, 30, 15, colSurface2, colLine, 1)
	g.circle(dotR.Left+13, y+17, 3, colGreen)
	g.text(label, dotR.Left+20, y+2, w1-24, 30, 11, 500, colMuted, 0)
}

func (a *App) drawFeatures(g *gfx, L *layout) {
	items := []string{"精准帧控制", "键盘快捷键", "本地安全处理", "ZIP批量导出", "无水印"}
	total := int32(0)
	ws := make([]int32, len(items))
	gap := int32(10)
	for i, s := range items {
		ws[i] = g.textW(s, 12, 500) + 34
		total += ws[i]
		if i > 0 {
			total += gap
		}
	}
	x := (L.lw - total) / 2
	y := L.feats.Top
	for i, s := range items {
		w := ws[i]
		g.roundRect(x, y, w, chipH, 14, colSurface2, colLine, 1)
		g.circle(x+14, y+chipH/2, 3, colAccent)
		g.text(s, x+22, y, w-26, chipH, 12, 500, 0x00d6c4b6, 0)
		x += w + gap
	}
}

/* ---------------- 视频卡 ---------------- */

func (a *App) drawVideoCard(g *gfx, L *layout) {
	v := L.video
	g.roundRect(v.Left, v.Top, v.w(), v.h(), cardRad, colSurface, colLine, 1)

	if !a.ready {
		dz := rect{v.Left + 18, v.Top + 18, v.Right - 18, v.Bottom - 18}
		a.addHit("dropzone", dz, 1)
		if a.hover == "dropzone" {
			g.roundRect(dz.Left, dz.Top, dz.w(), dz.h(), 16, 0x001a1810, colAccent, 2)
		} else {
			g.roundRect(dz.Left, dz.Top, dz.w(), dz.h(), 16, colSurface, 0x004a3324, 2)
		}
		cx := dz.Left + dz.w()/2
		cy := dz.Top + dz.h()/2

		// 图标框 70x70
		g.roundRect(cx-35, cy-118, 70, 70, 18, colSurface2, colLine, 1)
		// 播放三角
		g.fill(cx-8, cy-98, 3, 22, 0x00f5e76e)
		g.fill(cx-5, cy-102, 3, 30, 0x00f5e76e)
		g.fill(cx-2, cy-106, 3, 38, 0x00f5e76e)
		g.fill(cx+1, cy-102, 3, 30, 0x00f5e76e)
		g.fill(cx+4, cy-98, 3, 22, 0x00f5e76e)

		g.text("点击或拖拽视频到此处", dz.Left, cy-30, dz.w(), 34, 20, 700, colText, 1)
		g.text("MP4 / MKV / AVI / HEVC / ProRes 都走内置 ffmpeg，不用装解码器",
			dz.Left, cy+8, dz.w(), 22, 13, 500, colMuted, 1)

		btn := rect{cx - 76, cy + 44, cx + 76, cy + 44 + 42}
		a.addHit("pick", btn, 1)
		g.roundRect(btn.Left, btn.Top, btn.w(), btn.h(), btnRad, colAccent, 0, 0)
		g.text("选择视频", btn.Left, btn.Top, btn.w(), btn.h(), 14, 700, colInk, 1)
		return
	}

	// 顶条
	tb := rect{v.Left, v.Top, v.Right, v.Top + 44}
	g.fill(tb.Left+1, tb.Top+1, tb.w()-2, tb.h()-1, colSurface2)
	g.text("⟳", tb.Left+18, tb.Top, 18, 44, 14, 700, colAccent, 0)
	g.text(a.name, tb.Left+40, tb.Top, tb.w()-420, 44, 13, 700, 0x00f5e7db, 0)
	// 更换文件：载入之后还能原地换片，不用关窗口重开
	rp := rect{tb.Right - 18 - 108, tb.Top + 8, tb.Right - 18, tb.Top + 8 + 28}
	a.addHit("repick", rp, 1)
	rpbg := uint32(0x002f2118)
	rpbd := uint32(0x004a3324)
	if a.hover == "repick" {
		rpbg = uint32(0x003a2a1e)
		rpbd = uint32(colAccent)
	}
	g.roundRect(rp.Left, rp.Top, rp.w(), rp.h(), 8, rpbg, rpbd, 1)
	g.text("⇄", rp.Left+12, rp.Top, 18, rp.h(), 13, 700, colAccent, 0)
	g.text("更换文件", rp.Left+32, rp.Top, rp.w()-38, rp.h(), 12, 700, colAccent, 0)
	meta := fmt.Sprintf("%d×%d · %.1f fps · %s", a.info.Width, a.info.Height, a.info.FPS, fmtTime(a.info.Duration))
	g.text(meta, rp.Left-14-282, tb.Top, 282, 44, 12, 500, colMuted, 2)

	// 舞台
	stageH := v.h() - 44 - timelineH - ctrlH
	st := rect{v.Left, tb.Bottom, v.Right, tb.Bottom + stageH}
	g.fill(st.Left, st.Top, st.w(), st.h(), colBlack)
	a.drawStage(g, st)

	// 时间轴
	tl := rect{v.Left, st.Bottom, v.Right, st.Bottom + timelineH}
	a.drawTimeline(g, tl)

	// 控制台
	ct := rect{v.Left, tl.Bottom, v.Right, v.Bottom}
	a.drawControls(g, ct)
}

func (a *App) drawStage(g *gfx, st rect) {
	if a.drag == "timeline" && a.info.Duration > 0 {
		if a.drawSheetCell(g, st, a.curAt/a.info.Duration) {
			a.stageBadge(g, st)
			return
		}
	}
	pic := a.curBmp
	if pic == nil {
		g.text("正在取画面…", st.Left, st.Top, st.w(), st.h(), 13, 500, colMuted, 1)
		return
	}
	// 等比缩放居中
	sw, sh := float64(pic.W), float64(pic.H)
	bw, bh := float64(st.w()), float64(st.h())
	sc := bw / sw
	if sh*sc > bh {
		sc = bh / sh
	}
	dw := int32(sw * sc)
	dh := int32(sh * sc)
	dx := st.Left + (st.w()-dw)/2
	dy := st.Top + (st.h()-dh)/2
	pic.blit(g.hdc, g.px(dx), g.px(dy), g.px(dw), g.px(dh))

	a.stageBadge(g, st)
}

func (a *App) stageBadge(g *gfx, st rect) {
	label := fmtTime(a.curAt) + "  ·  第 " + fmtNum(int(a.curAt*a.info.FPS)+1) + " 帧"
	tw := g.textW(label, 12, 500) + 24
	px := st.Left + 16
	py := st.Bottom - 16 - 26
	g.roundRect(px, py, tw, 26, 13, 0x001a0f08, 0x001a1410, 1)
	g.text(label, px, py, tw, 26, 12, 500, 0x00fbf6d7, 1)
}

/* ---------------- 时间轴 ---------------- */

func (a *App) drawTimeline(g *gfx, tl rect) {
	trackY := tl.Top + 26
	trackX := tl.Left + 20
	trackW := tl.w() - 40
	track := rect{trackX, trackY, trackX + trackW, trackY + 6}

	a.addHit("timeline", rect{trackX - 6, trackY - 12, trackX + trackW + 6, trackY + 18}, 1)

	g.roundRect(track.Left, track.Top, trackW, 6, 3, 0x0034201a, 0, 0)

	frac := float64(0)
	if a.info.Duration > 0 {
		frac = a.curAt / a.info.Duration
	}
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	pw := int32(float64(trackW) * frac)
	if pw > 0 {
		g.roundRect(track.Left, track.Top, pw, 6, 3, colAccent2, 0, 0)
		g.roundRect(track.Left+max32(0, pw-40), track.Top, min32(pw, 40), 6, 3, colAccent, 0, 0)
	}
	// 已截取的帧打点
	for _, f := range a.frames {
		if a.info.Duration <= 0 {
			continue
		}
		d := int32(float64(trackW) * (f.Time / a.info.Duration))
		if d < 0 || d > trackW {
			continue
		}
		g.circle(track.Left+d, track.Top+3, 3, colAccent)
	}
	// 手柄
	hx := track.Left + int32(float64(trackW)*frac)
	g.circle(hx, track.Top+3, 7, colWhite)
	g.circle(hx, track.Top+3, 4, colAccent)
}

/* ---------------- 控制条 ---------------- */

func (a *App) drawControls(g *gfx, ct rect) {
	g.hline(ct.Left+1, ct.Top, ct.w()-2, colLine)

	rowY := ct.Top + 18
	bw := int32(46)
	bh := int32(38)
	gap := int32(10)

	center := ct.Left + ct.w()/2
	dispW := int32(150)

	// 左侧三个
	x := center - dispW/2 - gap - bw*3 - gap*2
	btns := []struct {
		id, label string
	}{
		{"first", "|◀"},
		{"prevsec", "1s ◀"},
		{"prevframe", "◀ 1f"},
	}
	for _, b := range btns {
		r := rect{x, rowY, x + bw + 6, rowY + bh}
		a.addHit("nav:"+b.id, r, 1)
		bg := uint32(colBtnBg)
		tc := uint32(0x00c8b6a8)
		if a.hover == "nav:"+b.id {
			bg = uint32(0x002e2116)
			tc = colAccent
		}
		g.roundRect(r.Left, r.Top, r.w(), r.h(), 10, bg, colLine, 1)
		g.text(b.label, r.Left, r.Top, r.w(), r.h(), 12, 700, tc, 1)
		x += bw + 6 + gap
	}

	// 中间时间
	tx := center - dispW/2
	g.text(fmtTime(a.curAt), tx, rowY - 2, dispW, 24, 19, 700, colWhite, 1)
	cnt := fmt.Sprintf("第 %s / %s 帧", fmtNum(int(a.curAt*a.info.FPS)+1), fmtNum(int(a.info.Duration*a.info.FPS)))
	g.text(cnt, tx, rowY + 20, dispW, 16, 11, 500, colMuted, 1)

	// 右侧三个
	x = center + dispW/2 + gap
	btns2 := []struct{ id, label string }{
		{"nextframe", "1f ▶"},
		{"nextsec", "1s ▶"},
		{"last", "▶|"},
	}
	for _, b := range btns2 {
		r := rect{x, rowY, x + bw + 6, rowY + bh}
		a.addHit("nav:"+b.id, r, 1)
		bg := uint32(colBtnBg)
		tc := uint32(0x00c8b6a8)
		if a.hover == "nav:"+b.id {
			bg = uint32(0x002e2116)
			tc = colAccent
		}
		g.roundRect(r.Left, r.Top, r.w(), r.h(), 10, bg, colLine, 1)
		g.text(b.label, r.Left, r.Top, r.w(), r.h(), 12, 700, tc, 1)
		x += bw + 6 + gap
	}

	// 第二行三个大按钮
	ay := rowY + bh + 16
	aw := (ct.w() - 40 - 20) / 3
	b1 := rect{ct.Left + 20, ay, ct.Left + 20 + aw, ay + 46}
	a.addHit("jumpfirst", b1, 1)
	g.roundRect(b1.Left, b1.Top, b1.w(), b1.h(), btnRad, colBtnBg, colLine, 1)
	g.text("第一帧", b1.Left, b1.Top, b1.w(), b1.h(), 14, 600, 0x00e3d3c7, 1)

	b2 := rect{b1.Right + 10, ay, b1.Right + 10 + aw, ay + 46}
	a.addHit("capture", b2, 1)
	g.roundRect(b2.Left, b2.Top, b2.w(), b2.h(), btnRad, colAccent, 0, 0)
	g.text("截取此帧", b2.Left, b2.Top, b2.w(), b2.h(), 14, 700, colInk, 1)

	b3 := rect{b2.Right + 10, ay, b2.Right + 10 + aw, ay + 46}
	a.addHit("jumplast", b3, 1)
	g.roundRect(b3.Left, b3.Top, b3.w(), b3.h(), btnRad, colBtnBg, colLine, 1)
	g.text("最后一帧", b3.Left, b3.Top, b3.w(), b3.h(), 14, 600, 0x00e3d3c7, 1)

	// 快捷键提示
	hy := ay + 46 + 14
	hints := []string{"← / → 一帧", "Shift + ← / → 一秒", "Home / End 首尾", "C 截取"}
	total := int32(0)
	ws := make([]int32, len(hints))
	for i, h := range hints {
		ws[i] = g.textW(h, 11, 500) + 14
		total += ws[i]
		if i > 0 {
			total += 18
		}
	}
	hx := ct.Left + (ct.w()-total)/2
	for i, h := range hints {
		g.text(h, hx, hy, ws[i], 18, 11, 500, colHint, 1)
		hx += ws[i] + 18
	}
}

/* ---------------- toast ---------------- */

func (a *App) drawToast(g *gfx, L *layout) {
	if a.toast == "" {
		return
	}
	t := time.Since(a.toastAt)
	alpha := float64(1)
	if t < 150*time.Millisecond {
		alpha = float64(t) / float64(150*time.Millisecond)
	}
	if t > 2200*time.Millisecond {
		alpha = 1 - float64(t-2200*time.Millisecond)/float64(300*time.Millisecond)
	}
	if alpha <= 0 {
		return
	}
	w := g.textW(a.toast, 13, 500) + 44
	x := (L.lw - w) / 2
	y := L.lh - 66
	g.roundRect(x, y, w, 40, 20, 0x00211710, 0x00473325, 1)
	g.text(a.toast, x, y, w, 40, 13, 500, colText, 1)
}

func (a *App) showToast(s string) {
	a.toast = s
	a.toastAt = time.Now()
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 小工具 ---------------- */

func fmtTime(t float64) string {
	if t < 0 {
		t = 0
	}
	m := int(t) / 60
	s := t - float64(m*60)
	return fmt.Sprintf("%d:%06.3f", m, s)
}

func fmtNum(n int) string {
	if n < 0 {
		n = 0
	}
	return fmt.Sprintf("%d", n)
}

func fileBase(p string) string {
	b := filepath.Base(p)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

func (a *App) addHit(id string, r rect, cur int32) {
	// 绘制坐标带 g.oy（滚动偏移），命中区必须用同一偏移，否则滚动后按钮点不中
	if a.hitOY != 0 {
		r.Top += a.hitOY
		r.Bottom += a.hitOY
	}
	a.hits = append(a.hits, hit{ID: id, R: r, Cur: cur})
}

func (a *App) hitAt(x, y int32) *hit {
	for i := len(a.hits) - 1; i >= 0; i-- {
		if a.hits[i].R.in(x, y) {
			return &a.hits[i]
		}
	}
	return nil
}
