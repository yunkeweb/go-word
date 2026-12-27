# GoWord

中文文档 | [English](README.md)

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/yunkeweb/go-word.svg)](https://pkg.go.dev/github.com/yunkeweb/go-word)
[![CI](https://github.com/yunkeweb/go-word/actions/workflows/test.yml/badge.svg)](https://github.com/yunkeweb/go-word/actions/workflows/test.yml)
[![License: LGPL v3](https://img.shields.io/badge/License-LGPL%20v3-blue.svg)](LICENSE)

**GoWord** 是纯 Go 实现的 Microsoft Word 文档库，面向原生 **OpenXML Word 2007（`.docx`）** 的创建、读取、填充与合并，移植自 [PHPWord](https://github.com/PHPOffice/PHPWord) 的核心架构。

公开 API 沿用 PHPWord 命名（`AddSection`、`AddText`、`IOFactory`、`TemplateProcessor`），并使用惯用的 Go 类型与 `error` 返回。

## 核心特性

- **Zero External Dependencies（零第三方依赖）** — 100% Go 标准库（`encoding/xml`、`archive/zip`、`image`、`sync`）。`go.mod` 不含任何外部 `require`。
- **DOCX 转 HTML** — 支持片段、完整页面和 `io.Writer` 流式输出，并提供转换诊断、ZIP 读取限制与图片 URL 回调；无需 cgo 或外部 Office 软件。
- **DOCX 转 HTML 命令行** — 安装 `goword` 后即可进行单文件或批量转换，支持递归批量保留输入目录结构、独立图片资源、原子输出、JSON 诊断和 ZIP 资源预算，覆盖 Windows、Linux 与 macOS。
- **SDT 结构化表单控件** — `AddSDTText`、`AddSDTDropdown`、`AddSDTDate`、`AddSDTCheckbox` 写出 Word 内容控件（`w:sdt` → `w:sdtPr` → `w:sdtContent`），复选框使用 Word 2010 `w14:checkbox`。
- **表格高级版式** — 跨页重复页眉（`w:tblHeader`，`SetHeader` / `SetHeaderRow`）、行禁止跨页断裂（`w:cantSplit`）、单元格垂直对齐（`SetVAlign`）与文本方向（`SetTextDirection`）。
- **平铺 / 图片水印** — `SetTextWatermark(text, WatermarkOptions{Tile, Angle, …})` 写出 3×3 VML 网格；`SetImageWatermark` / `SetImageWatermarkFile` 写入洗白图片水印。
- **区域编辑例外** — `Protect` 仍写出 `w:documentProtection`；段落、单元格或表格上的 `AllowEdit("Everyone")` 包裹 `w:permStart` / `w:permEnd`，这些区域在保护开启后仍可编辑。
- **Office Math (OMML)** — `AddMath` 将基础 LaTeX（`\frac{a}{b}`、`x^{2}`、`\sqrt{x_1}`、`\pi`）转译为 Word 原生 `m:oMathPara` / `m:oMath` 公式，可在公式编辑器中双击编辑。
- **Document Merger（无损文档合并）** — `AppendDocument` 克隆源节，并重映射冲突的样式 ID、书签名以及图片 `rId` / 媒体部件，多份文档拼接后资源彼此隔离。
- **DrawingML & Charts** — 柱状、条形、折线、饼图、面积图、堆叠图与双轴组合图，以及矢量形状与文本框（`wps:wsp`、`w:txbxContent`），支持填充、边框与内嵌文字。
- **Streaming Parser（流式解析）** — `StreamExtractText` / `StreamExtractImages` 以 \(O(1)\) 额外内存遍历 `.docx` ZIP，边读边输出段落文本与图片。
- **可控 ZIP 读取预算** — `ReadOptions` 可限制压缩包大小、单部件解压大小、声明的解压总量和条目数；通过新增 `WithOptions` API 启用，值为 0 时保持旧接口的无限制行为。
- **Template Engine v2** — `${variable}` 占位符、嵌套 `${block}` 循环、二元比较 `${if}` / `${endif}`，以及 `${var | pipe}` 链式过滤器（`formatDate`、`formatCurrency`、`trim`、`upper`、`lower`、`truncate`、`default`）。
- **Advanced Layout（高级排版）** — 多节横纵向混排、多栏排版（`w:cols`）、TOC 自动目录、VML 水印与只读文档保护。

此外还包括：嵌套表格、页眉页脚、图片、列表、脚注/尾注、书签与内部超链接、Markdown/HTML 导入、DOCX 转 HTML、批注、修订、流式 `Save` / `StreamWriter`，以及 `sync.Pool` 缓冲复用。

## 安装

```sh
go get github.com/yunkeweb/go-word@v0.19.0
```

需要 **Go 1.21** 或更高版本。

使用 `go install github.com/yunkeweb/go-word/cmd/goword@v0.19.0` 安装转换命令。批量转换、目录结构保留、图片资源导出、诊断和资源限制见[命令行指南](https://go-word.yunkeweb.com/zh/guide/cli)。

## v0.15.0：DOCX 转 HTML

`RenderHTMLFile` 返回 HTML 字节，由调用方使用 `os.WriteFile` 保存；也可先加载文档，再用 `Document.WriteHTML` 直接写入目标。[DOCX 转 HTML 指南](https://go-word.yunkeweb.com/zh/guide/docx-to-html) 提供完整程序、全部七个入口、图片处理、诊断和 ZIP 读取限制说明。

渲染器支持嵌套列表与编号、DOM 表格合并属性、书签、分节、可选页眉页脚、字段缓存、脚注/尾注/批注、修订和只读内容控件。转换目标是可读的 HTML，不保证 Word 分页或任意 DOCX 的完整保真；严格模式只检查保留的 DOM 元素，不覆盖读取阶段遗漏的内容。

**v0.14.0 内容完整性：** 字段缓存结果会保留，悬空脚注/尾注/批注引用保留可见编号但不生成坏链接，`RevisionMode` 可选择最终稿、原稿或修订标记输出。结构化文档标签会保留可见值和元数据，不会生成表单提交或脚本行为。

**v0.15.0 复杂对象：** DrawingML 形状和文本框会保留安全的几何、填充、边框、旋转、翻转及内部文字，并输出为 HTML/CSS 容器。图表输出为不依赖 JavaScript 的语义化表格，包含标题、图例、系列、类别、数值和组合图坐标轴信息。缺失图表缓存和未知 DrawingML 结构会通过诊断保留，并提供可读降级输出。外链图片默认不会下载。

**v0.16.0 表格与字体保真：** DOCX 表格网格、尺寸、边框、间距、单元格格式及合并信息会保留到 DOM 和 HTML；脚本字体与主题色 tint/shade 也会保留。跨行合并中断或结构不一致时，受影响单元格的内容仍可见。

升级时请使用具名字段初始化样式。`style.ListItem` 和 `style.Spacing` 在 v0.13.0 新增了字段；v0.16.0 为 `style.Font` 和 `style.Table` 新增字段，原有按位置初始化的字面量需要调整。详见[升级说明](https://go-word.yunkeweb.com/zh/guide/docx-to-html#升级至-v0-16-0)和[更新日志](CHANGELOG.md)。

**v0.13.0 修复：** 启用 `Standalone: true` 和 `IncludeCSS: true` 后，HTML 按各节纸张尺寸、方向与页边距保留屏幕及打印版心宽度；超链接明确指定的颜色与下划线设置覆盖浏览器默认样式。屏幕预览向下延伸，不复现 Word 自动分页；同时包含 v0.12.1 的 DOCX 样式继承修复。

### v0.13.0 的 DOCX 转 HTML 保真度提升

v0.13.0 保持现有 HTML API 兼容，并增加段落分页提示、分节页眉页脚容器、简单默认页眉页脚的安全打印重复、重复表头、固定表格布局、边框、间距和单元格内边距、EMU 图片尺寸与环绕元数据、主题字体/颜色解析、字体回退及更多段落度量。未知图片环绕仍会保留图片，并通过 `HTMLDiagnostic`（严格模式下返回错误）报告。屏幕输出仍是流式分节，不是 Word 分页引擎。浏览器与打印边界请参阅 [DOCX 转 HTML 指南](https://go-word.yunkeweb.com/zh/guide/docx-to-html)。

## 快速开始

创建一份受保护的表单：SDT 控件、跨页重复表头、平铺斜向水印，以及可编辑例外区域：

```go
package main

import (
	"log"

	"github.com/yunkeweb/go-word"
	"github.com/yunkeweb/go-word/style"
)

func main() {
	doc := word.New()
	doc.SetDefaultFontName("Calibri")

	doc.SetTextWatermark("CONFIDENTIAL", word.WatermarkOptions{
		Angle: -45, Color: "C0C0C0", FontSize: 36, Opacity: 0.28,
		Tile: true, Rows: 3, Cols: 3,
	})
	if err := doc.Protect(word.ProtectTypeReadOnly, "goword"); err != nil {
		log.Fatal(err)
	}

	sec := doc.AddSection()
	sec.AddTitle("GoWord v0.16.0", 1)
	sec.AddSDTText("Full name", "full_name", "Enter full name")
	sec.AddSDTDropdown("Department", "dept", map[string]string{
		"eng": "Engineering",
		"hr":  "Human Resources",
	})
	sec.AddSDTDate("Start date", "start_date", "yyyy-MM-dd")
	sec.AddText("Party A: ________________").AllowEdit("Everyone")

	tbl := sec.AddTable(style.Table{Width: 9000})
	hdr := tbl.AddRow()
	tbl.SetHeaderRow(hdr)
	hdr.SetCantSplit(true)
	hdr.AddCell(3000).SetVAlign("center").AddText("Field", style.Font{Bold: true})
	hdr.AddCell(6000).SetVAlign("center").AddText("Value", style.Font{Bold: true})
	row := tbl.AddRow()
	row.AddCell(3000).SetTextDirection("tbRl").AddText("备注")
	row.AddCell(6000).AllowEdit("Everyone").AddText("CN-2026-001")

	if err := doc.Save("hello.docx"); err != nil {
		log.Fatal(err)
	}
}
```

可运行示例：

| 示例 | 内容 |
| --- | --- |
| [`examples/v0.9.0_sdt`](examples/v0.9.0_sdt) | 纯文本、下拉、日期、复选框 SDT |
| [`examples/v0.9.0_table_advanced`](examples/v0.9.0_table_advanced) | `tblHeader`、`cantSplit`、`vAlign`、`textDirection` |
| [`examples/v0.9.0_watermark_security`](examples/v0.9.0_watermark_security) | 平铺文字水印、图片洗白、`AllowEdit` |
| [`examples/v0.8.0_demo`](examples/v0.8.0_demo) | OMML、DrawingML 形状、分栏、`AppendDocument` |
| [`examples/read_limits`](examples/read_limits) | 使用 `ReadOptions` 设置 ZIP 读取预算 |
| [`examples/docx_to_html`](examples/docx_to_html) | 将 DOCX DOM 渲染为完整 HTML 页面 |
| [`examples/simple`](examples/simple) | 样式、标题与第一份 `.docx` |

包文档：[pkg.go.dev/github.com/yunkeweb/go-word](https://pkg.go.dev/github.com/yunkeweb/go-word)。站点：[go-word.yunkeweb.com](https://go-word.yunkeweb.com/zh/)。请查看 [DOCX 转 HTML 指南](https://go-word.yunkeweb.com/zh/guide/docx-to-html)，了解文件转换、图片资源、诊断和严格模式。

## 全要素矩阵

[`tests/matrix`](tests/matrix) 会写出 80 份随机组合的 `.docx`，覆盖 v0.1.0 至 v0.9.0 的全部公开 API（排版、多节、页眉页脚、表格、图片/形状、TOC/书签/批注、OMML、图表、SDT、水印/保护）。产物落在 `./test_output_docs`（已 gitignore）。

```sh
go run ./tests/matrix
go run tests/matrix/validate_reader.go
```

`validate_reader.go` 用 `word.Open` / `word.Read`、`word.StreamExtractText`、`word.StreamExtractImages` 反向解包（库中没有 `ReadDOM`）。80 份文档矩阵可以在本地生成并用 Go 反向解析；在 Microsoft Word 中打开文件属于可选的 Windows 手工检查。

## 文档合并

```go
dst := word.New()
src := word.New()
// ... 分别填充两份文档 ...
if err := dst.AppendDocument(src, word.MergeOptions{
	StylePrefix:    "src_",
	BookmarkPrefix: "src_",
	SectionBreak:   "nextPage",
}); err != nil {
	log.Fatal(err)
}
```

冲突的段落样式名与书签名会加上前缀；写出 ZIP 时图片部件获得新的关系 ID。

## 读取与模板 API

- 读取器在 DOCX 往返中恢复 section 属性、常用页眉页脚、脚注尾注、批注、修订和列表编号。
- `TemplateProcessor.SetValue` 支持跨相邻 Word 文本 run 的宏替换，并保留 run 属性。
- `NewWithOptions` 为每个文档隔离默认字体，`ValidatePackage` 提供 ZIP/XML/关系/书签诊断。

详见[读取与诊断指南](docs/zh/guide/diagnostics.md)。

## 开源协议

GNU Lesser General Public License version 3，与 PHPWord 同族。详见 [LICENSE](LICENSE)。
