# GoWord

[中文文档](README_zh-CN.md) | English

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/yunkeweb/go-word.svg)](https://pkg.go.dev/github.com/yunkeweb/go-word)
[![CI](https://github.com/yunkeweb/go-word/actions/workflows/test.yml/badge.svg)](https://github.com/yunkeweb/go-word/actions/workflows/test.yml)
[![License: LGPL v3](https://img.shields.io/badge/License-LGPL%20v3-blue.svg)](LICENSE)

**GoWord** is a pure-Go library for creating, reading, filling, and merging Microsoft Word documents. It writes native **OpenXML Word 2007 (`.docx`)** packages and ports the core architecture of [PHPWord](https://github.com/PHPOffice/PHPWord).

The public API keeps PHPWord names (`AddSection`, `AddText`, `IOFactory`, `TemplateProcessor`) with idiomatic Go types and `error` returns.

## Features

- **Zero External Dependencies** — 100% Go standard library (`encoding/xml`, `archive/zip`, `image`, `sync`). `go.mod` has no third-party `require`.
- **DOCX to HTML** — render documents as fragments or standalone pages, stream output to `io.Writer`, and inspect conversion diagnostics. Configure ZIP read limits and image URLs without cgo or an external office suite.
- **DOCX to HTML CLI** — install `goword` for atomic single-file and batch conversion, recursive batches that preserve input directories, separate image resources, JSON diagnostics, and bounded ZIP reads on Windows, Linux, and macOS.
- **SDT form controls** — `AddSDTText`, `AddSDTDropdown`, `AddSDTDate`, and `AddSDTCheckbox` emit Word content controls (`w:sdt` → `w:sdtPr` → `w:sdtContent`), including Word 2010 `w14:checkbox`.
- **Table Mechanics Plus** — repeating headers (`w:tblHeader` via `SetHeader` / `SetHeaderRow`), unbreakable rows (`w:cantSplit`), cell vertical align (`SetVAlign`), and text direction (`SetTextDirection`).
- **Tiled / image watermarks** — `SetTextWatermark(text, WatermarkOptions{Tile, Angle, …})` writes a 3×3 VML grid; `SetImageWatermark` / `SetImageWatermarkFile` add a washout picture watermark.
- **Region edit exceptions** — `Protect` still writes `w:documentProtection`; `AllowEdit("Everyone")` on a paragraph, cell, or table wraps `w:permStart` / `w:permEnd` so those ranges stay editable.
- **Office Math (OMML)** — `AddMath` turns basic LaTeX (`\frac{a}{b}`, `x^{2}`, `\sqrt{x_1}`, `\pi`) into Word-native `m:oMathPara` / `m:oMath` equations that open in the built-in equation editor.
- **Document Merger** — `AppendDocument` clones source sections and remaps colliding style IDs, bookmark names, and image `rId` / media parts so several `.docx` trees splice without resource clashes.
- **DrawingML & Charts** — bar, column, line, pie, area, stacked, and dual-axis combo charts, plus vector shapes and text boxes (`wps:wsp`, `w:txbxContent`) with fill, outline, and inner text.
- **Streaming Parser** — `StreamExtractText` / `StreamExtractImages` walk a `.docx` ZIP with \(O(1)\) extra memory, emitting paragraphs and pictures as they are read.
- **Bounded ZIP reads** — `ReadOptions` limits archive bytes, uncompressed part size, total declared expansion, and entry count through additive `WithOptions` APIs; zero keeps legacy unlimited behavior.
- **Template Engine v2** — `${variable}` placeholders, nested `${block}` loops, binary `${if}` / `${endif}` clipping, and chained `${var | pipe}` filters (`formatDate`, `formatCurrency`, `trim`, `upper`, `lower`, `truncate`, `default`).
- **Advanced Layout** — mixed portrait/landscape sections, multi-column layout (`w:cols`), automatic TOC, VML watermarks, and read-only document protection.

Also included: tables with nested cells, headers/footers, images, lists, footnotes/endnotes, bookmarks and internal hyperlinks, Markdown/HTML import, DOCX to HTML rendering, comments, track changes, a streaming `Save` / `StreamWriter`, and `sync.Pool` buffer reuse.

## Installation

```sh
go get github.com/yunkeweb/go-word@v0.19.0
```

Requires **Go 1.21+**.

Install the converter with `go install github.com/yunkeweb/go-word/cmd/goword@v0.19.0`. See the [CLI guide](https://go-word.yunkeweb.com/guide/cli) for batch conversion, directory preservation, image resource export, diagnostics, and resource limits.

## DOCX to HTML in v0.16.0

`RenderHTMLFile` returns HTML bytes. Save them with `os.WriteFile`, or load a document and use `Document.WriteHTML` for direct writer output. The [DOCX to HTML guide](https://go-word.yunkeweb.com/guide/docx-to-html) includes complete programs, all seven entry points, image handling, diagnostics, and ZIP read limits.

The renderer supports nested lists and numbering, DOM table merges, bookmarks, section boundaries, optional headers/footers, cached fields, notes and comments, tracked revisions, and read-only content controls. Conversion targets readable HTML; Word pagination and arbitrary DOCX fidelity are not guaranteed. Strict mode checks retained DOM elements, not content omitted during reading.

**v0.14.0 content integrity:** Cached field results remain visible, dangling note/comment references keep their numbers without broken links, and `RevisionMode` selects final, original, or markup output. Structured document tags retain their visible value and metadata without generating form submission or script behavior.

**v0.15.0 complex objects:** DrawingML shapes and text boxes retain safe geometry, fill, outline, rotation, flipping, and inner text as HTML/CSS containers. Charts are rendered as JavaScript-free semantic tables with titles, legends, series, categories, values, and combo-axis metadata. Missing chart caches and unknown drawing structures remain visible through diagnostics and readable fallback output. External image URLs are not downloaded by default.

**v0.16.0 table and typography fidelity:** DOCX table grids, dimensions, borders, spacing, cell formatting, and merge metadata are retained in the DOM and HTML; script-specific fonts and theme tint/shade colors are also preserved. Interrupted or inconsistent vertical merges keep affected cell content visible.

When upgrading, use keyed style literals. `style.ListItem` and `style.Spacing` gained fields in v0.13.0; v0.16.0 adds fields to `style.Font` and `style.Table`, so existing unkeyed literals for those types need updates. See the [upgrade notes](https://go-word.yunkeweb.com/guide/docx-to-html#upgrading-to-v0-16-0) and [changelog](CHANGELOG.md).

**v0.13.0 fixes:** With `Standalone: true` and `IncludeCSS: true`, HTML uses each section's paper size, orientation and margins to preserve the DOCX content width on screen and when printing. Explicit hyperlink colors and underline settings override browser defaults. Screen previews grow vertically; Word's automatic pagination is not reproduced. The DOCX style inheritance fixes from v0.12.1 remain included.

### DOCX to HTML fidelity work for v0.13.0

The v0.13.0 renderer keeps the existing HTML APIs and adds paragraph pagination hints, section-aware header/footer containers, safe print repetition for a simple default header/footer pair, repeating table headers, fixed table layout, borders, spacing and cell padding, EMU image dimensions and wrapping metadata, theme font/color resolution, font fallback and additional paragraph metrics. Unknown image wrapping remains visible and is reported through `HTMLDiagnostic` (or strict mode). Screen output still uses flowing sections; it is not a Word pagination engine. See the [DOCX to HTML guide](https://go-word.yunkeweb.com/guide/docx-to-html) for browser and print boundaries.

## Quick Start

Create a protected form with SDT controls, a repeating table header, a tiled diagonal watermark, and an editable exception range:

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
	row.AddCell(3000).SetTextDirection("tbRl").AddText("Note")
	row.AddCell(6000).AllowEdit("Everyone").AddText("CN-2026-001")

	if err := doc.Save("hello.docx"); err != nil {
		log.Fatal(err)
	}
}
```

Runnable samples:

| Example | What it shows |
| --- | --- |
| [`examples/v0.9.0_sdt`](examples/v0.9.0_sdt) | Plain text, drop-down, date, checkbox SDT |
| [`examples/v0.9.0_table_advanced`](examples/v0.9.0_table_advanced) | `tblHeader`, `cantSplit`, `vAlign`, `textDirection` |
| [`examples/v0.9.0_watermark_security`](examples/v0.9.0_watermark_security) | Tiled text watermark, image washout, `AllowEdit` |
| [`examples/v0.8.0_demo`](examples/v0.8.0_demo) | OMML, DrawingML shapes, columns, `AppendDocument` |
| [`examples/read_limits`](examples/read_limits) | Bounded ZIP reads with `ReadOptions` |
| [`examples/docx_to_html`](examples/docx_to_html) | Render a DOCX DOM as standalone HTML |
| [`examples/simple`](examples/simple) | Styles, titles, and a first `.docx` |

API reference: [pkg.go.dev/github.com/yunkeweb/go-word](https://pkg.go.dev/github.com/yunkeweb/go-word). Site: [go-word.yunkeweb.com](https://go-word.yunkeweb.com/). The [DOCX to HTML guide](https://go-word.yunkeweb.com/guide/docx-to-html) covers file conversion, image assets, diagnostics, and strict mode.

## Full-feature matrix

[`tests/matrix`](tests/matrix) writes 80 randomly combined `.docx` files covering every public API from v0.1.0 through v0.9.0 (typography, multi-section, headers/footers, tables, images/shapes, TOC/bookmarks/comments, OMML, charts, SDT, watermark/protection). Generated files stay in `./test_output_docs` (gitignored).

```sh
go run ./tests/matrix
go run tests/matrix/validate_reader.go
```

`validate_reader.go` reverse-parses each file through `word.Open` / `word.Read`, `word.StreamExtractText`, and `word.StreamExtractImages` (there is no `ReadDOM`). The 80-document matrix can be generated and reverse-parsed locally; opening files in Microsoft Word remains an optional Windows-only manual check.

## Document merger

```go
dst := word.New()
src := word.New()
// ... fill both documents ...
if err := dst.AppendDocument(src, word.MergeOptions{
	StylePrefix:    "src_",
	BookmarkPrefix: "src_",
	SectionBreak:   "nextPage",
}); err != nil {
	log.Fatal(err)
}
```

Colliding paragraph style names and bookmark names are prefixed; image parts receive fresh relationship IDs when the package is written.

## Reader and template APIs

- The reader restores section properties, common header/footer parts, notes, comments, tracked changes, and list numbering during DOCX round trips.
- `TemplateProcessor.SetValue` recognizes macros split across adjacent Word text runs while retaining run properties.
- `NewWithOptions` isolates default font settings per document, and `ValidatePackage` reports ZIP/XML/relationship/bookmark diagnostics.

See the [reader and diagnostics guide](docs/guide/diagnostics.md).

## License

GNU Lesser General Public License version 3, same family as PHPWord. See [LICENSE](LICENSE).
