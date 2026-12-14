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
2. **右键 → 属性 → 勾上「解除锁定」→ 确定**（不勾的话每次双击都会弹「无法验证发布者」，默认按钮还是取消）
3. 双击

窗口是自己的：没有地址栏，图标、标题、窗口大小都是这个程序的，关掉窗口进程就退。

没买代码签名证书，所以 Windows 会提示"未知发布者"，这是正常的，不是报错。

双击没反应的话，看 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log`。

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

结构：`embed` 把 `web/` 打进二进制，进程里起一个只监听 `127.0.0.1` 的 HTTP 服务，再用 WebView2 开窗口。

启动顺序有三层：先查注册表看有没有 WebView2 运行时，有就在本进程里开窗口；没有就用 Edge / Chrome 的 `--app`；再没有就用默认浏览器。十秒还没看到窗口，会自动把页面丢给默认浏览器，不会出现点了没反应。

## License

[MIT](LICENSE)