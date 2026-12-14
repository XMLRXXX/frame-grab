# FrameGrab 视频抽帧

把视频拆成一帧一帧的图片，不糊、不带进度条、不用手动暂停。

Windows 单文件 exe，6.0MB。拖进去就能用，不装运行库。

[![release](https://img.shields.io/github/v/release/XMLRXXX/frame-grab?label=release)](https://github.com/XMLRXXX/frame-grab/releases/latest)
[![downloads](https://img.shields.io/github/downloads/XMLRXXX/frame-grab/total?label=downloads)](https://github.com/XMLRXXX/frame-grab/releases)
[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/frame-grab/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/frame-grab?label=license)](LICENSE)

<img src="docs/screenshot.png" alt="主界面">

## 为什么另做一个

系统截图只能存正在看的那一帧，还带着播放器边框。要一批干净的图——教程封面、每 3 秒一帧做对比、按段落配文稿——就得一帧一帧拖进度条，十张图能耗半小时。

这个工具就是把这半小时压成点两下。

## 功能

- **逐帧定位**：`←` `→` 走一帧，`Shift + ←/→` 走一秒，`Home` / `End` 跳首尾，`C` 截取
- **四种批量方式**：每 N 秒、每 N 帧、指定时间点（逗号分隔）、均匀间隔（指定总张数）
- **输出格式**：PNG / JPG / WebP，可限制在 1920 或 1280 宽以内
- **结果管理**：缩略图网格、单张下载、勾选批量导出 ZIP、时间轴打点
- 动手前会先告诉你「将添加 N 帧」

## 安装

1. 下载 [FrameGrab.exe](https://github.com/XMLRXXX/frame-grab/releases/latest/download/FrameGrab.exe)
2. **右键 → 属性 → 勾上「解除锁定」→ 确定**（不勾的话每次双击都弹「无法验证发布者」，默认按钮还是取消）
3. 双击

窗口没有地址栏，走的是系统 Edge / Chrome 的「应用模式」。Win10 / Win11 自带 Edge，不用另外装。

没买代码签名证书，Windows 提示"未知发布者"是正常的。

机器上既没有 Edge 也没有 Chrome，会自动用默认浏览器打开，功能一样。启动 8 秒还没出窗口也会自动转过去，不会出现双击没反应。

真出问题看 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log`。

## 用法

拖视频进去 → 用方向键找到位置 → 点「截取此帧」，或者右边选批量方式 → 勾选后导出 ZIP。

按秒还是按帧：按秒均匀撒点，适合做概览；按帧精确落位，适合对齐某个动作的起始瞬间。30 FPS 的视频，一帧约 33 毫秒。

默认每 2 秒抽一张。抽 200 帧以上会问一次，因为要占点内存。

## 常见问题

**点了批量添加，界面像卡住了。**
没卡，在逐帧解码。一到两百帧要等几十秒，中间没有进度条。判断方法：看缩略图是不是还在陆续增加，看任务管理器里 CPU 有没有负载。

**导出没有声音。**
抽的是图，不是片段。

**视频打不开。**
格式取决于系统浏览器的解码能力，MP4 / WebM 一般没问题，冷门封装格式可能不支持。

**图片存哪了。**
走浏览器的下载设置，默认在「下载」文件夹，第一次可能会问你选位置。

## 自己编译

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -H=windowsgui" -o FrameGrab.exe .
```

`-H=windowsgui` 是为了不弹黑窗口，出错时改用系统弹窗。

结构：`embed` 把 `web/` 打进二进制，进程里起一个只监听 `127.0.0.1` 的 HTTP 服务，再用 Edge 的 `--app` 打开，所以窗口没有地址栏。

浏览器的启动进程退出后服务不跟着退，继续给页面供数据，页面不再请求 60 秒后才结束。启动 8 秒还没收到任何页面请求，就直接交给默认浏览器。

## License

[MIT](LICENSE)