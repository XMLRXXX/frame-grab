# FrameGrab 视频抽帧

把视频拆成一帧一帧的图片，不糊、不带进度条、不用手动暂停。一次能排一批视频，跑完各自打一个 ZIP。

Windows 单文件 exe，约 97MB（里面塞了一份 ffmpeg，见下面「内置 ffmpeg」）。双击就能用，不装运行库。

[![release](https://img.shields.io/github/v/release/XMLRXXX/frame-grab?label=release)](https://github.com/XMLRXXX/frame-grab/releases/latest)
[![downloads](https://img.shields.io/github/downloads/XMLRXXX/frame-grab/total?label=downloads)](https://github.com/XMLRXXX/frame-grab/releases)
[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/frame-grab/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/frame-grab?label=license)](LICENSE)

> 同系列：[ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote)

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
- **队列**：一次多选一批视频，统一参数挨个跑，每个视频单独出一个 ZIP
- **进度条**：批量抽帧有百分比、已用时间、剩余时间，随时能取消
- 动手前会先告诉你「将添加 N 帧」

## 安装

1. 下载 [FrameGrab.exe](https://github.com/XMLRXXX/frame-grab/releases/latest/download/FrameGrab.exe)
2. 双击就能用，单文件；只需要系统自带的 WebView2 运行时（Win10 1903 以后基本都有，没有会自动退回 Edge 应用模式）

窗口是自己的原生窗口：自己的图标、自己的标题栏、任务栏里单独一个图标，不是拿浏览器套的。

Win10 1903 以后和 Win11 基本都自带 WebView2 运行时（装过 Office、微信、QQ 的机器一般都有）。万一没有，会自动退回系统 Edge 的应用模式，功能一样。

没买代码签名证书，Windows 可能提示"未知发布者"。从 GitHub 下载的 exe 记得右键 → 属性 → 勾「解除锁定」→ 确定。

真出问题看 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log`。

## 用法

点「选择视频」→ 用方向键找到位置 → 点「截取此帧」，或者右边选批量方式 → 勾选后导出 ZIP。

**一次处理一批视频**：点「选择视频」时按住 Ctrl 多选，或者在队列里点「继续添加」。队列会按当前设置（每 N 秒 / 每 N 帧 / 指定时间 / 均匀间隔、格式、尺寸）挨个处理，
每个视频跑完自动打一个 `视频名_抽帧_N张.zip`，然后释放内存再跑下一个。跑十个视频也不会越跑越卡。

<img src="docs/screenshot-queue.png" alt="队列">

**为什么要点按钮选，不能只拖？** 拖进来的文件浏览器只给内容、不给完整路径，内置 ffmpeg 没法按路径读。所以拖拽只对系统能解的格式有效；拖进来发现解不开时，会提示你用「选择视频」重选一次。

**MKV / AVI / HEVC 的表现**：能拖时间轴、能逐帧、能批量截，但**没有实时播放**——页面上是一张随时间轴变的静帧，不是视频流。抽帧工具本来也不靠播放找画面。

## 操作大全

| 控件 | 作用 | 说明 |
|---|---|---|
| 选择视频 | 弹系统文件对话框 | 单选=直接进播放器；按住 Ctrl 多选=进队列 |
| 拖拽视频 | 把文件拖进虚线框 | 拖进来的文件浏览器不给真实路径，MP4/WebM 能放，MKV/AVI 还是要用「选择视频」重选 |
| ← / → | 前后一帧 | 需要先点一下播放器区域，让键盘焦点在页面上 |
| Shift + ← / → | 前后一秒 | 同上 |
| Home / End | 跳到首尾 | 同上 |
| C | 截取当前帧 | 同上 |
| 批量添加帧 | 按右侧设置一次抽一批 | 超过 50 帧会先问一句；跑的时候按钮变「取消」 |
| 取帧方式 | 每 N 秒 / 每 N 帧 / 指定时间 / 均匀间隔 | 指定时间用英文逗号分隔，如 `1, 3.5, 8` |
| 格式 / 尺寸 | PNG / JPG / WebP，限制在 1920 / 1280 | 「原始分辨率」上限 4096 宽，超过会缩 |
| 下载选中的帧 | 只打包打勾的帧 | 取消全选后可以逐张挑 |
| 队列：开始处理 | 按当前设置跑整条队列 | 跑的时候变「取消」，当前这一帧抽完就停，已导出的 ZIP 不回滚 |
| 队列：清空队列 | 清掉还没跑的条目 | 正在跑的时候不让清，先取消 |

按秒还是按帧：按秒均匀撒点，适合做概览；按帧精确落位，适合对齐某个动作的起始瞬间。30 FPS 的视频，一帧约 33 毫秒。

默认每 2 秒抽一张。抽 200 帧以上会问一次，因为要占点内存。

## 常见问题

**点了批量添加，界面像卡住了。**
没卡，在逐帧解码。按钮下面有进度条：已经抽了几帧、百分比、已用多少秒、还剩多少秒。一到两百帧通常几十秒，缩略图每 10 帧刷新一次。

**队列跑完只下了一个 ZIP？**
队列是每个视频单独触发一次下载。浏览器（包括程序内窗口）第一次会问「是否允许下载多个文件」，选允许，后面就不会再问。被拦下的那次不会重试，重新点「开始处理」只会跑没完成的条目。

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
goversioninfo -64 -o rsrc_windows_amd64.syso -icon build/icon.ico -manifest build/app.manifest build/versioninfo.json

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=$(cat VERSION)" -o FrameGrab.exe .
```

Windows 上直接双击 `build.bat` 也行，版本号从 `VERSION` 读，上面两步它都做了。
`rsrc_windows_amd64.syso` 要留在根目录——Go 只自动链接包目录下的 `.syso`。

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
- 体积代价：exe 从 6MB 涨到约 97MB。介意可以删掉 `bin/ffmpeg.exe` 重新编译，程序会退回系统解码，只支持 MP4 / WebM。

## 已知限制

- **拖拽拿不到真实路径**：这是浏览器的规矩，不是程序偷懒。MKV / AVI 拖进来会提示用「选择视频」重选一次。
- **队列走内置 ffmpeg**：所以队列里看不到实时画面，也不依赖播放器；MP4 也按 ffmpeg 解码，比播放器逐帧略慢，但格式通吃。
- **队列按「假设帧率」算帧数**：选「每 N 帧」时用的是右侧那个 FPS 下拉框，不是视频真实帧率；按秒 / 按时间点不受影响。
- **原始分辨率上限 4096 宽**：8K 素材会被缩到 4096。
- **没有代码签名**：Windows 可能提示「未知发布者」，右键属性勾「解除锁定」即可。

## 更新日志

每个版本改了什么见 [CHANGELOG.md](CHANGELOG.md)，历史版本与下载在 [Releases](https://github.com/XMLRXXX/frame-grab/releases)。

## License

本仓库代码 [MIT](LICENSE)。分发的 exe 里包含 GPLv3 的 ffmpeg，其源码见
[FFmpeg](https://github.com/FFmpeg/FFmpeg) 与 [GyanD/codexffmpeg](https://github.com/GyanD/codexffmpeg)（含 Windows 构建配置）。