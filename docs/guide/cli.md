# DOCX to HTML CLI

GoWord v0.19.0 includes a pure-Go `goword` command for converting DOCX files without Microsoft Word, LibreOffice, cgo, or extra runtime dependencies. It can export embedded images as separate resources and preserve input subdirectories during recursive batch conversion.

## Install

```sh
go install github.com/yunkeweb/go-word/cmd/goword@v0.19.0
```

Or download the Windows, Linux, or macOS binary for your CPU architecture from the GitHub release.

## Convert files

```sh
goword convert input.docx -o output.html
goword convert input.docx --fragment -o fragment.html
goword convert input.docx --strict --headers-footers --revision markup -o output.html
goword convert input.docx -o output.html --image-dir output-assets
```

The default output is a standalone HTML page with built-in CSS. If `-o` is omitted for one input, the command writes a neighboring `.html` file. Existing files are protected; pass `--overwrite` to replace one. The command stages output in a temporary file in the destination directory and publishes it only after conversion succeeds.

## Export image resources

By default, images are embedded as data URIs. Pass `--image-dir DIR` to write images as separate files. For a single input, `DIR` is the resource directory; for batch conversion it is a base directory and each HTML gets an isolated `<output-name>_assets` subdirectory. Without `--image-dir`, no resource files are created. HTML uses relative URLs, so move the HTML and its resource directory together. Resource filenames are content-addressed and identical image bytes are written once per output. Resources are written before the HTML, which is published last.

## Batch conversion

```sh
goword convert "documents/*.docx" --output-dir html --jobs 4
goword convert documents --recursive --output-dir html --jobs 4
goword convert documents --recursive --output-dir html --preserve-structure
```

Directories are scanned non-recursively by default. Batch output uses each input's base name; duplicate output names are rejected before conversion. A failed input does not prevent other inputs from finishing, and any failure produces exit code `1`.

With `--preserve-structure`, recursive conversion of one directory keeps each DOCX's relative subdirectory under `--output-dir`. This allows inputs such as `documents/team-a/report.docx` and `documents/team-b/report.docx` to produce separate HTML files. The option requires one directory input, `--recursive`, and `--output-dir`; without it, flat batch behavior is unchanged. When `--image-dir` is also set, resource directories follow the same relative structure.

## Inspect diagnostics

```sh
goword inspect input.docx --json
goword convert input.docx -o output.html --diagnostics diagnostics.json
goword convert input.docx -o output.html --diagnostics -
```

The JSON report contains ordered per-file results, renderer diagnostics, errors, and success/failure counts. `inspect` loads and renders in memory to report the same compatibility diagnostics without writing HTML. Strict mode fails when the renderer reports unsupported content. Diagnostics only cover content retained by the DOCX reader; successful strict conversion does not guarantee lossless or pixel-identical Word layout.

## Resource limits and exit status

The CLI defaults to a 64 MiB compressed archive limit, 32 MiB per uncompressed ZIP member, 256 MiB total declared uncompressed size, and 4096 ZIP entries. Size flags accept integer byte counts; set `--max-archive`, `--max-part`, `--max-total`, or `--max-entries` to adjust a limit, and `0` disables that individual limit. `--jobs` defaults to one worker. Ctrl+C stops scheduling work.

Exit codes are `0` for success, `1` for conversion or output failure, and `2` for invalid command usage. `--revision` accepts `final`, `original`, or `markup`.
