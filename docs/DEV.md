# FrameGrab 开发与构建

写给要改代码、自己编译或替换内置组件的人；普通使用看仓库根目录的 [README](../README.md)。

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
internal/app/         Win32 窗口、GDI 绘制、布局、交互、业务（theme.go 配色/主题 token，theme_windows.go 系统主题与标题栏同步）
internal/ffmpeg/      内嵌 ffmpeg 的释放与调用
web/                  WebView2 时代的旧前端，1.7.0 起不再编译进 exe
```

## 内置 ffmpeg

`internal/ffmpeg/bin/ffmpeg.exe` 是 [GyanD/codexffmpeg](https://github.com/GyanD/codexffmpeg) 的 7.1 essentials 静态版（GPLv3 构建），
编译时用 `go:embed` 打进 exe，第一次用到时才释放到 `%LOCALAPPDATA%\TinyTools\FrameGrab\ffmpeg-7.1.exe`，之后复用。

- 它只被用来做三件事：`ffmpeg -i 文件` 读时长和编码；`ffmpeg -ss 秒 -i 文件 -frames:v 1` 取一帧；一次拼出时间轴上的缩略图带。
- 想换成自己的 ffmpeg：把同名的 exe 丢进 `internal/ffmpeg/bin/` 再编译即可，参数是标准 ffmpeg 语法。
- 体积代价：exe 约 92MB。介意可以删掉那个 exe 重新编译，程序会提示「安装包不完整」。

## 组成与引用

- **自身实现**：视频抽帧界面与逻辑（逐帧定位、批量抽帧、时间轴打点、结果网格与 ZIP 导出、队列），以及内置 FFmpeg 的释放与调用。
- **被同系列引用**：[FrameToolbox](https://github.com/XMLRXXX/frame-toolbox) 从本仓库 v1.11.1 拆出，沿用「视频抽帧」页、窗口外壳与构建方式（详见 FrameToolbox 仓库 docs/DEV.md 的「组成与引用」）。
- **引用的其他同系列代码**：无。本仓库不引用 FrameToolbox / ChatClean / PhoneRemote 的代码，同系列仅 README 互链。
- **第三方组件**：内置 FFmpeg 7.1（GyanD/codexffmpeg essentials，GPLv3，独立进程调用、未修改源码）；Go 依赖 `golang.org/x/image`；其余为 Go 标准库与 Windows 系统 API。

