这个目录放内置的 ffmpeg.exe（编译时会被 go:embed 打进 exe）。

仓库里不带这个文件（87MB），编译前先拉一次：

  Windows:  powershell -ExecutionPolicy Bypass -File tools\fetch-ffmpeg.ps1
  Linux/macOS: bash tools/fetch-ffmpeg.sh

拉的是 GyanD/codexffmpeg 的 7.1 essentials 静态版，只有 ffmpeg.exe 一个文件。
不拉也能编译（bin 里只要有本文件），但程序会提示「安装包不完整」。
