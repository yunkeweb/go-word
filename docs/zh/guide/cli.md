# DOCX 转 HTML 命令行工具

GoWord v0.19.0 提供纯 Go 的 `goword` 命令，可在不安装 Microsoft Word、LibreOffice、cgo 或额外运行时依赖的情况下转换 DOCX，支持导出独立图片资源和递归批量转换时保留输入子目录。

## 安装

```sh
go install github.com/yunkeweb/go-word/cmd/goword@v0.19.0
```

也可从 GitHub Release 下载适用于 Windows、Linux 或 macOS 及对应 CPU 架构的二进制文件。

## 转换文件

```sh
goword convert input.docx -o output.html
goword convert input.docx --fragment -o fragment.html
goword convert input.docx --strict --headers-footers --revision markup -o output.html
goword convert input.docx -o output.html --image-dir output-assets
```

默认生成带内置 CSS 的完整 HTML 页面。单个输入未指定 `-o` 时，会在旁边生成同名 `.html` 文件。默认保护已存在的文件；使用 `--overwrite` 才会替换。命令先在目标目录写入临时文件，转换成功后才发布目标文件。

## 导出图片资源

默认会将图片以内嵌 data URI 写入 HTML。指定 `--image-dir DIR` 可将图片写入独立文件。单文件转换时，`DIR` 是资源目录；批量转换时，它是基础目录，每个 HTML 会分配一个独立的 `<输出文件名>_assets` 子目录。不指定 `--image-dir` 时不会创建资源文件。HTML 使用相对 URL，移动或发布时请将 HTML 与资源目录放在一起。资源按内容哈希命名，同一输出中的相同图片字节只写一份。命令会先写资源，最后发布 HTML。

## 批量转换

```sh
goword convert "documents/*.docx" --output-dir html --jobs 4
goword convert documents --recursive --output-dir html --jobs 4
goword convert documents --recursive --output-dir html --preserve-structure
```

目录默认只扫描当前层；`--recursive` 启用递归。批量输出使用输入文件名，若输出文件名冲突，会在转换前拒绝执行。某个输入失败不会阻止其他文件完成，任何失败都会返回退出码 `1`。

使用 `--preserve-structure` 时，递归转换单个目录会在 `--output-dir` 下保留每个 DOCX 的相对目录。例如 `documents/team-a/report.docx` 和 `documents/team-b/report.docx` 会分别输出到不同子目录。该选项要求一个目录输入、`--recursive` 和 `--output-dir`；未启用时保持原有扁平批量输出。若同时指定 `--image-dir`，图片资源目录也会保留相同的相对结构。

## 检查诊断

```sh
goword inspect input.docx --json
goword convert input.docx -o output.html --diagnostics diagnostics.json
goword convert input.docx -o output.html --diagnostics -
```

JSON 报告包含按输入顺序排列的逐文件结果、渲染诊断、错误及成功/失败计数。`inspect` 会在内存中读取并渲染以生成相同的兼容性诊断，但不写 HTML。严格模式会在渲染器发现不支持内容时失败。诊断只覆盖 DOCX 读取器保留到 DOM 的内容；严格模式成功不代表无损转换或与 Word 像素级一致。

## 资源限制与退出码

CLI 默认限制：压缩包 64 MiB、单个解压 ZIP 部件 32 MiB、所有部件声明解压大小合计 256 MiB、ZIP 条目 4096 个。大小选项接收整数**字节数**。可用 `--max-archive`、`--max-part`、`--max-total` 和 `--max-entries` 分别调整；设为 `0` 表示关闭对应限制。`--jobs` 默认使用一个 worker。按 Ctrl+C 会停止派发新任务。

退出码：成功为 `0`，转换或输出失败为 `1`，命令用法错误为 `2`。`--revision` 支持 `final`、`original` 和 `markup`。
