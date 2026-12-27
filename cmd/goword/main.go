// Command goword converts DOCX files to HTML and reports conversion diagnostics.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	word "github.com/yunkeweb/go-word"
	"github.com/yunkeweb/go-word/element"
)

const version = "0.19.0"

type cliError struct {
	code int
	err  error
}

func (e *cliError) Error() string    { return e.err.Error() }
func fail(code int, err error) error { return &cliError{code: code, err: err} }

type report struct {
	Input       string                `json:"input"`
	Output      string                `json:"output,omitempty"`
	Diagnostics []word.HTMLDiagnostic `json:"diagnostics"`
	Error       string                `json:"error,omitempty"`
}
type summary struct {
	Version   string   `json:"version"`
	Results   []report `json:"results"`
	Succeeded int      `json:"succeeded"`
	Failed    int      `json:"failed"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		var ce *cliError
		if errors.As(err, &ce) {
			fmt.Fprintln(os.Stderr, ce.err)
			os.Exit(ce.code)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printHelp(stdout)
		return nil
	}
	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "goword %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return nil
	case "convert":
		return runConvert(ctx, args[1:], stdout, stderr, false)
	case "inspect":
		return runConvert(ctx, args[1:], stdout, stderr, true)
	default:
		return fail(2, fmt.Errorf("unknown command %q; run 'goword help'", args[0]))
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, `GoWord DOCX to HTML converter

Usage:
  goword convert <input.docx|glob|directory> [-o output.html|--output-dir DIR]
  goword inspect <input.docx|glob|directory> [--json]
  goword version

Convert options:
  -o, --output          Output HTML file (single input)
  --output-dir          Output directory for multiple inputs
  --image-dir           Export images instead of embedding them
  --recursive           Include DOCX files in nested directories
  --preserve-structure  Keep input subdirectories under --output-dir (requires --recursive)
  --jobs N              Maximum concurrent conversions (default 1)
  --overwrite           Replace existing output files
  --fragment            Emit an HTML fragment without document CSS
  --strict              Fail if unsupported content is diagnosed
  --headers-footers     Include headers and footers
  --revision MODE       final, original, or markup (default final)
  --diagnostics FILE    Write JSON report to FILE, or - for stdout
  --max-archive SIZE    Compressed DOCX limit (default 64MiB; 0 disables)
  --max-part SIZE       Uncompressed part limit (default 32MiB; 0 disables)
  --max-total SIZE      Total uncompressed parts limit (default 256MiB; 0 disables)
  --max-entries N       ZIP entry limit (default 4096; 0 disables)

Exit codes: 0 success, 1 conversion failure, 2 usage error.`)
}

type options struct {
	out, outDir, diag, imageDir                                              string
	recursive, preserveStructure, overwrite, fragment, strict, headers, json bool
	jobs, maxEntries                                                         int
	maxArchive, maxPart, maxTotal                                            int64
	revision                                                                 string
}

func parseOptions(args []string, inspect bool) (options, []string, error) {
	var o options
	fs := flag.NewFlagSet("goword", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.out, "o", "", "output HTML file")
	fs.StringVar(&o.out, "output", "", "output HTML file")
	fs.StringVar(&o.outDir, "output-dir", "", "output directory")
	fs.StringVar(&o.imageDir, "image-dir", "", "image resource directory")
	fs.BoolVar(&o.recursive, "recursive", false, "recurse into directories")
	fs.BoolVar(&o.preserveStructure, "preserve-structure", false, "preserve relative input directories in output")
	fs.IntVar(&o.jobs, "jobs", 1, "concurrent jobs")
	fs.BoolVar(&o.overwrite, "overwrite", false, "replace existing files")
	fs.BoolVar(&o.fragment, "fragment", false, "render fragment")
	fs.BoolVar(&o.strict, "strict", false, "fail on diagnostics")
	fs.BoolVar(&o.headers, "headers-footers", false, "include headers and footers")
	fs.StringVar(&o.revision, "revision", "final", "revision rendering mode")
	fs.StringVar(&o.diag, "diagnostics", "", "JSON diagnostics file or -")
	fs.BoolVar(&o.json, "json", false, "JSON report (inspect)")
	fs.Int64Var(&o.maxArchive, "max-archive", 64<<20, "compressed archive byte limit")
	fs.Int64Var(&o.maxPart, "max-part", 32<<20, "uncompressed part byte limit")
	fs.Int64Var(&o.maxTotal, "max-total", 256<<20, "total uncompressed byte limit")
	fs.IntVar(&o.maxEntries, "max-entries", 4096, "ZIP entry limit")
	args, positional := normalizeArgs(args)
	if err := fs.Parse(args); err != nil {
		return o, nil, fail(2, err)
	}
	inputs := append(positional, fs.Args()...)
	if len(inputs) == 0 {
		return o, nil, fail(2, errors.New("at least one input path is required"))
	}
	if o.jobs < 1 || o.maxArchive < 0 || o.maxPart < 0 || o.maxTotal < 0 || o.maxEntries < 0 {
		return o, nil, fail(2, errors.New("jobs must be positive and resource limits non-negative"))
	}
	if o.revision != "final" && o.revision != "original" && o.revision != "markup" {
		return o, nil, fail(2, errors.New("revision must be final, original, or markup"))
	}
	if inspect && (o.out != "" || o.outDir != "" || o.imageDir != "" || o.preserveStructure) {
		return o, nil, fail(2, errors.New("inspect does not accept output options"))
	}
	if !inspect && o.out != "" && o.outDir != "" {
		return o, nil, fail(2, errors.New("use either -o or --output-dir, not both"))
	}
	if !inspect && o.json {
		return o, nil, fail(2, errors.New("--json is only valid with inspect"))
	}
	if o.preserveStructure {
		if !o.recursive {
			return o, nil, fail(2, errors.New("--preserve-structure requires --recursive"))
		}
		if o.outDir == "" {
			return o, nil, fail(2, errors.New("--preserve-structure requires --output-dir"))
		}
		if len(inputs) != 1 {
			return o, nil, fail(2, errors.New("--preserve-structure requires exactly one directory input"))
		}
		info, err := os.Stat(inputs[0])
		if err != nil {
			return o, nil, fail(2, err)
		}
		if !info.IsDir() {
			return o, nil, fail(2, errors.New("--preserve-structure requires a directory input"))
		}
	}
	return o, inputs, nil
}

func normalizeArgs(args []string) ([]string, []string) {
	valueFlags := map[string]bool{"-o": true, "--output": true, "--output-dir": true, "--image-dir": true, "--jobs": true, "--revision": true, "--diagnostics": true, "--max-archive": true, "--max-part": true, "--max-total": true, "--max-entries": true}
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || a == "-" {
			positional = append(positional, a)
			continue
		}
		flags = append(flags, a)
		name := a
		if j := strings.IndexByte(a, '='); j >= 0 {
			name = a[:j]
		}
		if valueFlags[name] && !strings.Contains(a, "=") && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, positional
}

func runConvert(ctx context.Context, args []string, stdout, stderr io.Writer, inspect bool) error {
	o, patterns, err := parseOptions(args, inspect)
	if err != nil {
		return err
	}
	paths, err := discover(patterns, o.recursive)
	if err != nil {
		return fail(2, err)
	}
	if len(paths) == 0 {
		return fail(2, errors.New("no DOCX inputs found"))
	}
	var inputRoot string
	if o.preserveStructure {
		inputRoot, err = filepath.Abs(patterns[0])
		if err != nil {
			return fail(2, err)
		}
	}
	if !inspect && len(paths) == 1 && o.outDir == "" && o.out == "" {
		o.out = strings.TrimSuffix(paths[0], filepath.Ext(paths[0])) + ".html"
	}
	if !inspect && len(paths) > 1 && o.outDir == "" {
		return fail(2, errors.New("multiple inputs require --output-dir"))
	}
	outputs := make([]string, len(paths))
	if !inspect {
		for i, p := range paths {
			if o.outDir != "" {
				if o.preserveStructure {
					outputs[i], err = preservedOutputPath(inputRoot, p, o.outDir)
					if err != nil {
						return fail(2, err)
					}
				} else {
					outputs[i] = filepath.Join(o.outDir, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))+".html")
				}
			} else {
				outputs[i] = o.out
			}
		}
		if err := validateOutputs(paths, outputs, o.overwrite); err != nil {
			return fail(2, err)
		}
	}
	results := make([]report, len(paths))
	jobs := o.jobs
	if jobs > len(paths) {
		jobs = len(paths)
	}
	indices := make(chan int)
	var wg sync.WaitGroup
	readOpts := word.ReadOptions{MaxArchiveSize: o.maxArchive, MaxPartSize: o.maxPart, MaxTotalSize: o.maxTotal, MaxEntries: o.maxEntries}
	for n := 0; n < jobs; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range indices {
				if ctx.Err() != nil {
					results[i] = report{Input: paths[i], Error: ctx.Err().Error()}
					continue
				}
				results[i] = process(paths[i], outputs[i], o, readOpts, inspect)
			}
		}()
	}
	for i := range paths {
		indices <- i
	}
	close(indices)
	wg.Wait()
	s := summary{Version: version, Results: results}
	for _, r := range results {
		if r.Error != "" {
			s.Failed++
		} else {
			s.Succeeded++
		}
	}
	if o.diag != "" || inspect && o.json {
		var dst io.Writer = stdout
		if o.diag != "" && o.diag != "-" {
			f, e := os.Create(o.diag)
			if e != nil {
				return fail(1, e)
			}
			defer f.Close()
			dst = f
		}
		enc := json.NewEncoder(dst)
		enc.SetIndent("", "  ")
		if err := enc.Encode(s); err != nil {
			return fail(1, err)
		}
	} else {
		for _, r := range results {
			if r.Error != "" {
				fmt.Fprintf(stderr, "FAIL %s: %s\n", r.Input, r.Error)
			} else if !inspect {
				fmt.Fprintf(stdout, "OK   %s -> %s\n", r.Input, r.Output)
			}
		}
	}
	if s.Failed > 0 {
		return fail(1, fmt.Errorf("%d of %d input(s) failed", s.Failed, len(paths)))
	}
	return nil
}

func preservedOutputPath(inputRoot, input, outputDir string) (string, error) {
	rel, err := filepath.Rel(inputRoot, input)
	if err != nil {
		return "", err
	}
	rel = filepath.Clean(rel)
	if rel == "." || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("input is outside the preserve-structure root: %s", input)
	}
	rel = strings.TrimSuffix(rel, filepath.Ext(rel)) + ".html"
	return filepath.Join(outputDir, rel), nil
}

func process(input, output string, o options, ro word.ReadOptions, inspect bool) report {
	r := report{Input: input, Output: output, Diagnostics: []word.HTMLDiagnostic{}}
	d, err := word.LoadWithOptions(input, ro)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	mode := word.HTMLRevisionFinal
	if o.revision == "original" {
		mode = word.HTMLRevisionOriginal
	}
	if o.revision == "markup" {
		mode = word.HTMLRevisionMarkup
	}
	htmlOpts := word.HTMLOptions{Standalone: !o.fragment, IncludeCSS: !o.fragment, IncludeHeadersFooters: o.headers, Strict: o.strict, RevisionMode: mode}
	resources := make(map[string][]byte)
	if o.imageDir != "" && !inspect {
		assetDir := imageResourceDir(output, o)
		htmlOpts.ImageURL = func(img *element.Image) (string, error) {
			data := img.Data
			if len(data) == 0 {
				data = img.Media.Data
			}
			if len(data) == 0 {
				return "", errors.New("image has no embedded data")
			}
			ext, ok := imageExtension(data)
			if !ok {
				return "", errors.New("image format is not supported for resource export")
			}
			sum := sha256.Sum256(data)
			name := fmt.Sprintf("image-%x.%s", sum, ext)
			resources[name] = append([]byte(nil), data...)
			rel, err := filepath.Rel(filepath.Dir(output), filepath.Join(assetDir, name))
			if err != nil {
				return "", err
			}
			return filepath.ToSlash(rel), nil
		}
	}
	res, err := d.RenderHTMLWithDiagnostics(htmlOpts)
	r.Diagnostics = res.Diagnostics
	if err != nil {
		r.Error = err.Error()
		return r
	}
	if !inspect {
		var createdResources []string
		if len(resources) > 0 {
			createdResources, err = writeImageResources(imageResourceDir(output, o), resources)
			if err != nil {
				r.Error = err.Error()
				return r
			}
		}
		if err = writeAtomic(output, res.HTML, o.overwrite); err != nil {
			for _, path := range createdResources {
				_ = os.Remove(path)
			}
			r.Error = err.Error()
		}
	}
	return r
}

func imageResourceDir(output string, o options) string {
	stem := strings.TrimSuffix(filepath.Base(output), filepath.Ext(output))
	if o.imageDir == "" {
		return filepath.Join(filepath.Dir(output), stem+"_assets")
	}
	if o.outDir != "" {
		rel, err := filepath.Rel(o.outDir, output)
		if err == nil && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." {
			return filepath.Join(o.imageDir, filepath.Dir(rel), stem+"_assets")
		}
		return filepath.Join(o.imageDir, stem+"_assets")
	}
	return o.imageDir
}

func imageExtension(data []byte) (string, bool) {
	switch http.DetectContentType(data) {
	case "image/png":
		return "png", true
	case "image/jpeg":
		return "jpg", true
	case "image/gif":
		return "gif", true
	case "image/webp":
		return "webp", true
	case "image/bmp":
		return "bmp", true
	case "image/tiff":
		return "tif", true
	default:
		return "", false
	}
}

func writeImageResources(dir string, resources map[string][]byte) ([]string, error) {
	created := make([]string, 0, len(resources))
	cleanup := func() {
		for _, path := range created {
			_ = os.Remove(path)
		}
	}
	for name, data := range resources {
		path := filepath.Join(dir, name)
		if existing, err := os.ReadFile(path); err == nil {
			if !bytes.Equal(existing, data) {
				cleanup()
				return nil, fmt.Errorf("image resource exists with different content: %s", path)
			}
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			cleanup()
			return nil, err
		}
		if err := writeAtomic(path, data, false); err != nil {
			cleanup()
			return nil, err
		}
		created = append(created, path)
	}
	return created, nil
}

func writeAtomic(path string, data []byte, overwrite bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if !overwrite {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("output exists (use --overwrite): %s", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".goword-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if overwrite {
		return os.Rename(tmp, path)
	}
	// Linking the staged file atomically creates the destination only when it
	// does not already exist, including when another process races this write.
	if err := os.Link(tmp, path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("output exists (use --overwrite): %s", path)
		}
		return err
	}
	return nil
}

func discover(patterns []string, recursive bool) ([]string, error) {
	set := map[string]bool{}
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, err
		}
		if len(matches) == 0 {
			if _, e := os.Stat(pattern); e == nil {
				matches = []string{pattern}
			} else {
				return nil, fmt.Errorf("input not found: %s", pattern)
			}
		}
		for _, m := range matches {
			info, e := os.Stat(m)
			if e != nil {
				return nil, e
			}
			if info.IsDir() {
				walk := func(p string, d os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() && p != m && !recursive {
						return filepath.SkipDir
					}
					if !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".docx") {
						abs, _ := filepath.Abs(p)
						set[abs] = true
					}
					return nil
				}
				if err := filepath.WalkDir(m, walk); err != nil {
					return nil, err
				}
			} else if strings.EqualFold(filepath.Ext(m), ".docx") {
				abs, _ := filepath.Abs(m)
				set[abs] = true
			} else {
				return nil, fmt.Errorf("input is not a .docx file: %s", m)
			}
		}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

func validateOutputs(inputs, outputs []string, overwrite bool) error {
	seen := map[string]bool{}
	for i, p := range outputs {
		abs, e := filepath.Abs(p)
		if e != nil {
			return e
		}
		key := filepath.Clean(abs)
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			return fmt.Errorf("output path collision: %s", p)
		}
		seen[key] = true
		inAbs, _ := filepath.Abs(inputs[i])
		inputKey := filepath.Clean(inAbs)
		if runtime.GOOS == "windows" {
			inputKey = strings.ToLower(inputKey)
		}
		if key == inputKey {
			return fmt.Errorf("input and output paths are identical: %s", p)
		}
		if !overwrite {
			if _, e := os.Stat(p); e == nil {
				return fmt.Errorf("output exists (use --overwrite): %s", p)
			} else if !errors.Is(e, os.ErrNotExist) {
				return e
			}
		}
	}
	return nil
}
