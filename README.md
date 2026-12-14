# FrameGrab 视频抽帧

把视频拆成一帧一帧的图片，不糊、不带进度条、不用手动暂停。

Windows 单文件 exe，约 93MB（里面塞了一份 ffmpeg，见下面「内置 ffmpeg」）。双击就能用，不装运行库。

[![release](https://img.shields.io/github/v/release/XMLRXXX/frame-grab?label=release)](https://github.com/XMLRXXX/frame-grab/releases/latest)
[![downloads](https://img.shields.io/github/downloads/XMLRXXX/frame-grab/total?label=downloads)](https://github.com/XMLRXXX/frame-grab/releases)
[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/frame-grab/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/frame-grab?label=license)](LICENSE)

<img src="docs/screenshot.png" alt="主界面">

## 为什么另做一个

系统截图只能存正在看的那一帧，还带着播放器边框。要一批干净的图——教程封面、每 3 秒一帧做对比、按段落配文稿——就得一帧一帧拖进度条，十张图能耗半小时。

这个工具就是把这半小时压成点两下。

## 功能

- **格式**：MP4 / WebM 直接用系统解码；MKV / AVI / WMV / FLV / TS / HEVC / ProRes 等系统解不开的，自动切内置 ffmpeg 按帧取
- **逐帧定位**：`←` `→` 走一帧，`Shift + ←/→` 走一秒，`Home` / `End` 跳首尾，`C` 截取
- **四种批量方式**：每 N 秒、每 N 帧、指定时间点（逗号分隔）、均匀间隔（指定总张数）
- **输出格式**：PNG / JPG / WebP，可限制在 1920 或 1280 宽以内
- **结果管理**：缩略图网格、单张下载、勾选批量导出 ZIP、时间轴打点
- 动手前会先告诉你「将添加 N 帧」

## 安装

1. 下载 [FrameGrab.exe](https://github.com/XMLRXXX/frame-grab/releases/latest/download/FrameGrab.exe)
2. 双击就能用，单文件，不用装运行时

窗口是自己的原生窗口：自己的图标、自己的标题栏、任务栏里单独一个图标，不是拿浏览器套的。

Win10 1903 以后和 Win11 基本都自带 WebView2 运行时（装过 Office、微信、QQ 的机器一般都有）。万一没有，会自动退回系统 Edge 的应用模式，功能一样。

没买代码签名证书，Windows 可能提示"未知发布者"。从 GitHub 下载的 exe 记得右键 → 属性 → 勾「解除锁定」→ 确定。

真出问题看 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log`。

## 用法

点「选择视频」→ 用方向键找到位置 → 点「截取此帧」，或者右边选批量方式 → 勾选后导出 ZIP。

**为什么要点按钮选，不能只拖？** 拖进来的文件浏览器只给内容、不给完整路径，内置 ffmpeg 没法按路径读。所以拖拽只对系统能解的格式有效；拖进来发现解不开时，会提示你用「选择视频」重选一次。

**MKV / AVI / HEVC 的表现**：能拖时间轴、能逐帧、能批量截，但**没有实时播放**——页面上是一张随时间轴变的静帧，不是视频流。抽帧工具本来也不靠播放找画面。

按秒还是按帧：按秒均匀撒点，适合做概览；按帧精确落位，适合对齐某个动作的起始瞬间。30 FPS 的视频，一帧约 33 毫秒。

默认每 2 秒抽一张。抽 200 帧以上会问一次，因为要占点内存。

## 常见问题

**点了批量添加，界面像卡住了。**
没卡，在逐帧解码。一到两百帧要等几十秒，中间没有进度条。判断方法：看缩略图是不是还在陆续增加，看任务管理器里 CPU 有没有负载。

**导出没有声音。**
抽的是图，不是片段。

**视频打不开。**
先看提示：如果是「点选择视频用系统对话框重选」，说明拖进来的文件拿不到路径，重选一次就好。
重选还打不开，说明内置 ffmpeg 也读不出来——多半是纯音频文件或文件本身损坏，看 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log`。

**图片存哪了。**
走浏览器的下载设置，默认在「下载」文件夹，第一次可能会问你选位置。

## 自己编译

先把 ffmpeg 拉下来（87MB，仓库里不带）：

```bash
bash tools/fetch-ffmpeg.sh          # Linux / macOS
powershell -ExecutionPolicy Bypass -File tools\fetch-ffmpeg.ps1   # Windows
```

再编译：

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=1.5.2.2" -o FrameGrab.exe .
```

**不要加 `-s -w`**。剥符号表的 Go 程序内含大段嵌入资源，很容易被国产杀软按「代码混淆器 / 加壳」判掉，火绒实测会直接删除文件。

`-H=windowsgui` 是为了不弹黑窗口，出错时改用系统弹窗。

结构：`embed` 把 `web/` 打进二进制，进程里起一个只监听 `127.0.0.1` 的 HTTP 服务，再用 Edge 的 `--app` 打开，所以窗口没有地址栏。

浏览器的启动进程退出后服务不跟着退，继续给页面供数据，页面不再请求 60 秒后才结束。启动 8 秒还没收到任何页面请求，就直接交给默认浏览器。

## 内置 ffmpeg

<img src="docs/screenshot-ffmpeg.png" alt="MKV / AVI 用内置 ffmpeg 抽帧">

`bin/ffmpeg.exe` 是 [GyanD/codexffmpeg](https://github.com/GyanD/codexffmpeg) 的 7.1 essentials 静态版（GPLv3 构建），
编译时用 `go:embed` 打进 exe，第一次用到时才释放到 `%LOCALAPPDATA%\TinyTools\FrameGrab\ffmpeg-7.1.exe`，之后复用。

- 它只被用来做两件事：`ffmpeg -i 文件` 读时长和编码；`ffmpeg -ss 秒 -i 文件 -frames:v 1` 取一帧转 JPEG。
- 想换成自己的 ffmpeg：把同名的 exe 丢进 `bin/` 再编译即可，参数是标准 ffmpeg 语法。
- 体积代价：exe 从 6MB 涨到约 93MB。介意可以删掉 `bin/ffmpeg.exe` 重新编译，程序会退回系统解码，只支持 MP4 / WebM。

## License

本仓库代码 [MIT](LICENSE)。分发的 exe 里包含 GPLv3 的 ffmpeg，其源码见
[FFmpeg](https://github.com/FFmpeg/FFmpeg) 与 [GyanD/codexffmpeg](https://github.com/GyanD/codexffmpeg)（含 Windows 构建配置）。