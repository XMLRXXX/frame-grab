//go:build windows

package app

// layout 负责把逻辑尺寸算成各块矩形，并把可点击区域塞进 hits。
type layout struct {
	lw, lh int32

	appbar rect
	feats  rect

	left  rect // 左栏
	right rect // 右栏卡片

	video   rect // 视频卡
	results rect // 结果卡

	dropzone rect
	topbar   rect
	stage    rect
	timeline rect
	ctrl     rect

	resultHead rect
	resultGrid rect
	resultTabs rect

	contentH int32
	scrollMax int32
}

func (a *App) lw() int32 { return int32(float64(a.W)/a.scale + 0.5) }
func (a *App) lh() int32 { return int32(float64(a.H)/a.scale + 0.5) }

func (a *App) layout() *layout {
	L := &layout{lw: a.lw(), lh: a.lh()}

	L.appbar = rect{padX, 14, L.lw - padX, 14 + appbarH}
	L.feats = rect{padX, 56, L.lw - padX, 56 + chipH}

	top := int32(102)
	rightX := L.lw - padX - panelW
	leftW := rightX - gapMain - padX
	if leftW < 520 {
		leftW = 520
	}

	resultH := int32(296)
	videoH := int32(452)
	if a.ready {
		// 先按舞台 300 高算，视口不够就压缩舞台，尽量一屏放下
		videoH = 44 + 300 + timelineH + ctrlH
		avail := L.lh - 10 - resultH - 18 - top
		if videoH > avail {
			need := avail - (44 + timelineH + ctrlH)
			if need < 200 {
				need = 200
			}
			videoH = 44 + need + timelineH + ctrlH
		}
		// 视频已压到下限还放不下，让结果区让位，避免底部被窗口裁掉
		if over := top + videoH + 18 + resultH - (L.lh - 10); over > 0 {
			resultH -= over
			if resultH < 180 {
				resultH = 180
			}
		}
	}

	L.left = rect{padX, top, padX + leftW, top + videoH + 18 + resultH}
	L.right = rect{rightX, top, rightX + panelW, top + 700}

	L.video = rect{padX, top, padX + leftW, top + videoH}
	L.results = rect{padX, top + videoH + 18, padX + leftW, top + videoH + 18 + resultH}

	L.contentH = L.results.Bottom + 24
	L.scrollMax = L.contentH - (L.lh - 10)
	if L.scrollMax < 0 {
		L.scrollMax = 0
	}
	if a.scroll > L.scrollMax {
		a.scroll = L.scrollMax
	}
	if a.scroll < 0 {
		a.scroll = 0
	}
	return L
}