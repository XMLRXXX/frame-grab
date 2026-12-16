<div align="center">
  <img src="build/icon.png" width="112" alt="FrameGrab 图标">
  <h1>FrameGrab 视频抽帧</h1>
  <p>把视频拆成一帧一帧的图片，不糊、不带进度条、不用手动暂停。一次能排一批视频，跑完各自打一个 ZIP。</p>
  <p>
    <a href="https://github.com/XMLRXXX/frame-grab/releases/latest"><img src="https://img.shields.io/github/v/release/XMLRXXX/frame-grab?label=release" alt="release"></a>
    <a href="https://github.com/XMLRXXX/frame-grab/releases"><img src="https://img.shields.io/github/downloads/XMLRXXX/frame-grab/total?label=downloads" alt="downloads"></a>
    <img src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6" alt="platform">
    <a href="LICENSE"><img src="https://img.shields.io/github/license/XMLRXXX/frame-grab?label=license" alt="license"></a>
    <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="Go 1.23">
    <a href="https://github.com/XMLRXXX/frame-grab/actions/workflows/ci.yml"><img src="https://github.com/XMLRXXX/frame-grab/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  </p>
  <p><a href="https://github.com/XMLRXXX/frame-grab/releases/latest/download/FrameGrab.exe"><b>下载最新版 FrameGrab.exe</b></a></p>
</div>

> **TinyTools 系列**：[FrameToolbox 本地工具箱](https://github.com/XMLRXXX/frame-toolbox) · [FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) · [ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote) · [旧版存档](https://github.com/XMLRXXX/XMLRXXX)

Windows 单文件 exe，约 92MB（里面塞了一份 ffmpeg，见下面「内置 ffmpeg」）。双击就能用，不装运行库、不装浏览器内核。

<img src="docs/screenshot.png" alt="主界面">

## 组成与引用

- **自身实现**：视频抽帧界面与逻辑（逐帧定位、批量抽帧、时间轴打点、结果网格与 ZIP 导出、队列），以及内置 FFmpeg 的释放与调用。
- **被同系列引用**：[FrameToolbox](https://github.com/XMLRXXX/frame-toolbox) 从本仓库 v1.11.1 拆出，沿用「视频抽帧」页、窗口外壳与构建方式（详见 FrameToolbox 仓库的「组成与引用」）。
- **引用的其他同系列代码**：无。本仓库不引用 FrameToolbox / ChatClean / PhoneRemote 的代码，同系列仅 README 互链。
- **第三方组件**：内置 FFmpeg 7.1（GyanD/codexffmpeg essentials，GPLv3，独立进程调用、未修改源码）；Go 依赖 `golang.org/x/image`；其余为 Go 标准库与 Windows 系统 API。

## 为什么另做一个

系统截图只能存正在看的那一帧，还带着播放器边框。要一批干净的图——教程封面、每 3 秒一帧做对比、按段落配文稿——就得一帧一帧拖进度条，十张图能耗半小时。

这个工具就是把这半小时压成点两下。

## 功能

- **界面**：Win32 + GDI 自绘，跟原来的网页版长得一样；不套浏览器、不起本地服务、不开第二个窗口
- **格式**：MP4 / MKV / AVI / WMV / FLV / TS / HEVC / ProRes 全走内置 ffmpeg，不用装解码器
- **逐帧定位**：`←` `→` 走一帧，`Shift + ←/→` 走一秒，`Home` / `End` 跳首尾，`C` 截取
- **四种批量方式**：每 N 秒、每 N 帧、指定时间点（逗号分隔）、均匀间隔（指定总张数）
- **输出格式**：PNG / JPG / WebP，可限制在 1920 或 1280 宽以内
- **结果管理**：缩略图网格、单张保存、勾选导出 ZIP、时间轴打点
- **队列**：一次多选一批视频，统一参数挨个跑，每个视频单独出一个 ZIP
- **进度**：批量抽帧有百分比和剩余时间，随时能取消

## 安装

1. 下载 [FrameGrab.exe](https://github.com/XMLRXXX/frame-grab/releases/latest/download/FrameGrab.exe)
2. 双击就能用。单文件，没有安装程序，没有运行库依赖。

没买代码签名证书，Windows 可能提示「未知发布者」。从 GitHub 下载的 exe 记得右键 → 属性 → 勾「解除锁定」→ 确定。

真出问题看 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log`。

## 用法

点「选择视频」或把视频拖进窗口 → 用方向键找到位置 → 点「截取此帧」，或者右边选批量方式 → 勾选后导出 ZIP。

**一次处理一批视频**：点「选择视频」时按住 Ctrl 多选，或者在队列页签点「继续添加」。队列按当前设置挨个处理，
每个视频跑完打一个 `视频名_抽帧_N张.zip`，保存位置会问你一次。

## 操作大全

| 控件 | 作用 | 说明 |
|---|---|---|
| 选择视频 | 弹系统文件对话框 | 单选=直接载入；按住 Ctrl 多选=进队列 |
| 拖拽视频 | 把文件拖进窗口 | 拖进来直接载入 |
| ← / → | 前后一帧 | 窗口在前台就行，不用先点哪里 |
| Shift + ← / → | 前后一秒 | |
| Home / End | 跳到首尾 | |
| C | 截取当前帧 | |
| 批量添加帧 | 按右侧设置一次抽一批 | 超过 600 帧会先问一句；跑的时候按钮变「取消」 |
| 取帧方式 | 每 N 秒 / 每 N 帧 / 指定时间 / 均匀间隔 | 指定时间用英文逗号分隔，如 `1, 3.5, 8` |
| 格式 / 尺寸 | PNG / JPG / WebP，限制在 1920 / 1280 | 「原始分辨率」上限 4096 宽，超过会缩 |
| 下载选中的帧 | 只打包打勾的帧 | 取消全选后可以逐张挑 |
| 队列：开始处理 | 按当前设置跑整条队列 | 跑的时候变「取消」，当前这一帧抽完就停，已导出的 ZIP 不回滚 |

按秒还是按帧：按秒均匀撒点，适合做概览；按帧精确落位，适合对齐某个动作的起始瞬间。30 FPS 的视频，一帧约 33 毫秒。

## 命令行

不想开界面时可以直接用，程序跑完就退，不弹窗：

```
FrameGrab.exe --probe "D:\video.mp4"
FrameGrab.exe --frame "D:\video.mp4" 3.5
FrameGrab.exe --zip   "D:\video.mp4" "D:\输出目录"
```

`--frame` 取指定秒的一帧，输出到视频同目录的 `视频名_3.5s.png`；也可以在最后再加一个参数指定输出路径。
`--zip` 按「每 2 秒」抽一遍，打包成 `cli_test.zip` 放进你给的目录。
三个命令都把过程写进 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log`。

## 常见问题

**点了批量添加，看起来没反应。**
在逐帧解码，按钮上会显示进度。一到两百帧通常十几秒。

**视频打不开。**
多半是纯音频文件或文件本身坏了，看 `run.log` 里 ffmpeg 的原话。

**图片存哪了。**
第一次导出会弹文件夹选择框，选过之后这一轮都存同一个目录。

## 自己编译

先把 ffmpeg 拉下来（87MB，仓库里不带）：

```bash
bash tools/fetch-ffmpeg.sh                                       # Linux / macOS
powershell -ExecutionPolicy Bypass -File tools\fetch-ffmpeg.ps1   # Windows
```

再编译：

```bash
goversioninfo -64 -o cmd/framegrab/rsrc_windows_amd64.syso \
  -icon build/icon.ico -manifest build/app.manifest build/versioninfo.json

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=$(cat VERSION)" \
  -o FrameGrab.exe ./cmd/framegrab
```

Windows 上直接双击 `build.bat` 也行，版本号从 `VERSION` 读，上面两步它都做了。
`rsrc_windows_amd64.syso` 必须放在 `cmd/framegrab/` 里——Go 只自动链接**包目录**下的 `.syso`。

**不要加 `-s -w`**。剥符号表的 Go 程序内含大段嵌入资源，很容易被国产杀软按「代码混淆器 / 加壳」判掉，火绒实测会直接删除文件。

`-H=windowsgui` 是为了不弹黑窗口，出错时改用系统弹窗。

代码结构：

```
cmd/framegrab/        入口
internal/app/         Win32 窗口、GDI 绘制、布局、交互、业务
internal/ffmpeg/      内嵌 ffmpeg 的释放与调用
web/                  WebView2 时代的旧前端，1.7.0 起不再编译进 exe
```

## 内置 ffmpeg

`internal/ffmpeg/bin/ffmpeg.exe` 是 [GyanD/codexffmpeg](https://github.com/GyanD/codexffmpeg) 的 7.1 essentials 静态版（GPLv3 构建），
编译时用 `go:embed` 打进 exe，第一次用到时才释放到 `%LOCALAPPDATA%\TinyTools\FrameGrab\ffmpeg-7.1.exe`，之后复用。

- 它只被用来做三件事：`ffmpeg -i 文件` 读时长和编码；`ffmpeg -ss 秒 -i 文件 -frames:v 1` 取一帧；一次拼出时间轴上的缩略图带。
- 想换成自己的 ffmpeg：把同名的 exe 丢进 `internal/ffmpeg/bin/` 再编译即可，参数是标准 ffmpeg 语法。
- 体积代价：exe 约 92MB。介意可以删掉那个 exe 重新编译，程序会提示「安装包不完整」。

## 已知限制

- **原始分辨率上限 4096 宽**：8K 素材会被缩到 4096。
- **队列按「假设帧率」算帧数**：选「每 N 帧」时用的是右侧那个 FPS 下拉框，不是视频真实帧率；按秒 / 按时间点不受影响。
- **没有实时播放**：抽帧工具不需要连续播放，时间轴拖到哪就取哪一帧。
- **没有代码签名**：Windows 可能提示「未知发布者」，右键属性勾「解除锁定」即可。

## 回退到 1.6.x 的网页版

1.7.0 是整版重写（去掉 WebView2 和内置 HTTP 服务）。要回到旧版：

```bash
git checkout webview-final
```

Release 页里 1.6.x 的 exe 也一直留着。

## 更新日志

每个版本改了什么见 [CHANGELOG.md](CHANGELOG.md)，历史版本与下载在 [Releases](https://github.com/XMLRXXX/frame-grab/releases)。

## 参与贡献

欢迎提 Issue 或 PR，提交前请看 [CONTRIBUTING.md](CONTRIBUTING.md)；遇到安全问题请按 [SECURITY.md](SECURITY.md) 私下反馈。

## License

本仓库代码 [MIT](LICENSE)。分发的 exe 里包含 GPLv3 的 ffmpeg，其源码见
[FFmpeg](https://github.com/FFmpeg/FFmpeg) 与 [GyanD/codexffmpeg](https://github.com/GyanD/codexffmpeg)（含 Windows 构建配置）。