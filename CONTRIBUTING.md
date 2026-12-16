# 参与贡献

FrameGrab 是 TinyTools 系列中的一个独立仓库，欢迎提 Issue、修 Bug、补文档。

## 提 Issue

- 先搜一下已有 Issue，避免重复。
- Bug 请写清：Windows 版本、软件版本、视频格式 / 大致时长、复现步骤、期望结果、实际结果；有日志请贴 `%LOCALAPPDATA%\TinyTools\FrameGrab\run.log` 相关几行（注意打码隐私路径）。
- 功能建议直接说明使用场景，不用先写实现方案。

## 提 PR

1. 从 `main` 切分支，一个 PR 只做一件事。
2. 保持现有代码风格，不顺手格式化无关文件。
3. 涉及界面 / 交互的改动，附一张改动后的截图或验证步骤。
4. 提交前至少验证：

```bash
# 先准备内嵌 ffmpeg
bash tools/fetch-ffmpeg.sh   # 或 PowerShell 运行 tools\fetch-ffmpeg.ps1

# 交叉编译检查
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./cmd/framegrab

# Windows 本机完整构建（会生成图标与版本资源）
build.bat
```

  改了抽帧逻辑的，请再用一段本地视频实测单帧、批量、队列和取消。

5. PR 描述写清楚「改了什么、为什么改、怎么验证的」。

## 提交信息

用一句短句说明改动，例如 `fix: 修复长视频时间轴偏移`、`docs: 补充常见问题`。

## 许可

提交代码即表示同意按本仓库的 MIT License 发布；内置 FFmpeg 等第三方组件按各自许可证分发，详见 README。