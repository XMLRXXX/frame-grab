<div align="center">
  <img src="build/icon.png" width="112" alt="FrameGrab 图标">
  <h1>FrameGrab 视频抽帧</h1>
  <p>把视频拆成一帧一帧的图片，不糊、不带进度条、不用手动暂停。</p>
  <p>支持一次排队批量抽帧，每个视频跑完自动打一个 ZIP。Windows 单文件 exe，内置视频处理组件。</p>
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

> **TinyTools 系列**：[MusicSorter 歌单整理（桌面 / 安卓）](https://github.com/XMLRXXX/music-playlist-sorter) · [FrameToolbox 本地工具箱](https://github.com/XMLRXXX/frame-toolbox) · [FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) · [ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote) · [旧版存档](https://github.com/XMLRXXX/tinytools-archive)

---

## 应用截图

<img src="docs/screenshot.png" alt="FrameGrab 主界面">

## 核心特性

- **逐帧定位**：`←` / `→` 走一帧，`Shift + ←/→` 走一秒，`Home` / `End` 跳首尾，`C` 截取当前帧。
- **四种批量方式**：每 N 秒、每 N 帧、指定时间点（逗号分隔）、均匀间隔（指定总张数）。
- **格式覆盖**：MP4 / MKV / AVI / WMV / FLV / TS / HEVC / ProRes 全走内置 FFmpeg，不用另装解码器。
- **输出可控**：支持 PNG / JPG / WebP，可限制在 1920 或 1280 宽以内。
- **结果管理**：缩略图网格、单张保存、勾选导出 ZIP，支持时间轴打点。
- **批量队列**：一次多选一批视频，统一参数挨个处理，每个视频单独输出一个 ZIP。
- **进度与取消**：批量抽帧显示百分比和剩余时间，随时可以取消。
- **轻量单文件**：Win32 + GDI 自绘，不套浏览器、不起本地服务；不装运行库，不装浏览器内核。

## 快速开始

| 平台 | 文件 | 系统要求 |
|---|---|---|
| Windows 桌面版 | Release 附件 [`FrameGrab.exe`](https://github.com/XMLRXXX/frame-grab/releases/latest/download/FrameGrab.exe)（约 92MB，单文件） | Windows 10 / 11 64 位 |

下载时可同时下载 [`SHA256SUMS.txt`](https://github.com/XMLRXXX/frame-grab/releases/latest/download/SHA256SUMS.txt) 核对文件。

1. 下载 `FrameGrab.exe`，双击运行；没有安装程序，也没有运行库依赖。
2. 点「选择视频」或把视频拖进窗口，用方向键找到位置后点「截取此帧」；也可以右侧选批量方式，勾选后导出 ZIP。
3. 没买代码签名证书，Windows 可能提示「未知发布者」。从 GitHub 下载的 exe 记得右键 → 属性 → 勾「解除锁定」→ 确定。

## 使用说明

1. 点「选择视频」载入单个视频，按住 Ctrl 多选可以直接进入队列。
2. 用 `←` / `→`、`Shift + ←/→`、`Home` / `End` 定位，按 `C` 或点「截取此帧」保存当前帧。
3. 批量抽帧时在右侧选择方式、输出格式与尺寸，点「批量添加帧」，跑完勾选后导出 ZIP。
4. 队列页签点「继续添加」可继续排视频，点「开始处理」按当前设置挨个运行。

完整的快捷键表、操作大全、命令行、常见问题、已知限制与旧版回退见 **[docs/USAGE.md](docs/USAGE.md)**。

## 技术栈

- **语言**：Go 1.23
- **界面**：Win32 + GDI 自绘，无 WebView、无本地 HTTP 服务
- **媒体处理**：内置 FFmpeg 7.1（`go:embed`，首次使用时释放到本机），单文件 exe

## 开发与构建

自己编译、代码结构、组成与引用、内置 FFmpeg 的存放与替换整理在 [docs/DEV.md](docs/DEV.md)。每个版本改了什么见 [CHANGELOG.md](CHANGELOG.md)，历史版本与下载在 [Releases](https://github.com/XMLRXXX/frame-grab/releases)。

欢迎提 Issue 或 PR，提交前请看 [CONTRIBUTING.md](CONTRIBUTING.md)；遇到安全问题请按 [SECURITY.md](SECURITY.md) 私下反馈。

## 免责声明

- 本项目为个人开发的开源工具，与 FFmpeg 项目无隶属或官方关联。
- 软件按「现状」提供，不保证抽帧结果、帧数计算或格式兼容完全准确；处理前请自行备份原始视频与重要文件。
- 分发版本内含 GPLv3 的 FFmpeg，按其许可证及相关第三方条款执行。
- 请仅处理自己有权使用的视频素材，遵守著作权法规；因使用本工具造成的数据丢失、输出异常或其他损失，作者不承担责任。

## License

本仓库代码 [MIT](LICENSE)。分发的 exe 里包含 GPLv3 的 ffmpeg，其源码见
[FFmpeg](https://github.com/FFmpeg/FFmpeg) 与 [GyanD/codexffmpeg](https://github.com/GyanD/codexffmpeg)（含 Windows 构建配置）。