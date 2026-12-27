package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	word "github.com/yunkeweb/go-word"
)

func fixture(t *testing.T, dir, name string) string {
	t.Helper()
	d := word.New()
	d.AddSection().AddText("CLI fixture")
	p := filepath.Join(dir, name)
	if err := d.Save(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func imageFixture(t *testing.T, dir, name string) string {
	t.Helper()
	d := word.New()
	sec := d.AddSection()
	sec.AddText("image fixture")
	png, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/pZsAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	sec.AddImageBytes("untrusted-name.png", png)
	sec.AddImageBytes("duplicate.png", png)
	p := filepath.Join(dir, name)
	if err := d.Save(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseOptions(t *testing.T) {
	o, inputs, err := parseOptions([]string{"--revision", "markup", "--jobs", "2", "--image-dir", "assets", "in.docx"}, false)
	if err != nil || o.jobs != 2 || o.revision != "markup" || o.imageDir != "assets" || len(inputs) != 1 {
		t.Fatalf("parse: %#v %v %v", o, inputs, err)
	}
	if _, _, err = parseOptions([]string{"--jobs", "0", "in.docx"}, false); err == nil {
		t.Fatal("expected usage error")
	} else {
		var ce *cliError
		if !errors.As(err, &ce) || ce.code != 2 {
			t.Fatalf("usage exit code: %v", err)
		}
	}
	if _, _, err = parseOptions([]string{"--revision", "bad", "in.docx"}, false); err == nil {
		t.Fatal("expected revision error")
	}
}

func TestPreserveStructureRequiresSingleRecursiveDirectoryBatch(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.docx")
	if err := os.WriteFile(file, []byte("not needed"), 0600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
	}{
		{"recursive required", []string{"convert", "some-dir", "--output-dir", "out", "--preserve-structure"}},
		{"output directory required", []string{"convert", "some-dir", "--recursive", "--preserve-structure"}},
		{"single input required", []string{"convert", "one", "two", "--recursive", "--output-dir", "out", "--preserve-structure"}},
		{"directory input required", []string{"convert", file, "--recursive", "--output-dir", "out", "--preserve-structure"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			err := run(context.Background(), tt.args, &stdout, &stderr)
			var ce *cliError
			if !errors.As(err, &ce) || ce.code != 2 {
				t.Fatalf("expected usage error, got %v", err)
			}
		})
	}
}

func TestPreserveStructureKeepsNestedSameNameInputsSeparate(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "docs")
	for _, rel := range []string{filepath.Join("dept-a", "report.docx"), filepath.Join("dept-b", "report.docx")} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0755); err != nil {
			t.Fatal(err)
		}
		fixture(t, root, rel)
	}
	outDir := filepath.Join(dir, "html")
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{"convert", root, "--recursive", "--output-dir", outDir, "--preserve-structure", "--diagnostics", "-"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("convert: %v; %s", err, stderr.String())
	}
	for _, rel := range []string{filepath.Join("dept-a", "report.html"), filepath.Join("dept-b", "report.html")} {
		if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
			t.Fatalf("missing preserved output %q: %v", rel, err)
		}
	}
	var got summary
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("decode report: %v; %s", err, stdout.String())
	}
	if got.Succeeded != 2 || got.Results[0].Output != filepath.Join(outDir, "dept-a", "report.html") || got.Results[1].Output != filepath.Join(outDir, "dept-b", "report.html") {
		t.Fatalf("unexpected ordered report: %#v", got)
	}
	if err := run(context.Background(), []string{"convert", root, "--recursive", "--output-dir", outDir, "--preserve-structure"}, &stdout, &stderr); err == nil {
		t.Fatal("expected existing outputs to be protected")
	}
}

func TestPreserveStructureKeepsImageResourcesBesideMatchingOutput(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "docs")
	if err := os.MkdirAll(filepath.Join(root, "team"), 0755); err != nil {
		t.Fatal(err)
	}
	imageFixture(t, root, filepath.Join("team", "report.docx"))
	outDir := filepath.Join(dir, "html")
	assets := filepath.Join(dir, "assets")
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"convert", root, "--recursive", "--output-dir", outDir, "--preserve-structure", "--image-dir", assets}, &stdout, &stderr); err != nil {
		t.Fatalf("convert: %v; %s", err, stderr.String())
	}
	output := filepath.Join(outDir, "team", "report.html")
	html, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(html, []byte("../../assets/team/report_assets/image-")) {
		t.Fatalf("HTML does not point to matching preserved asset path: %s", html)
	}
	entries, err := os.ReadDir(filepath.Join(assets, "team", "report_assets"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("image resources: entries=%v err=%v", entries, err)
	}
}

func TestPreservedOutputPathRejectsInputOutsideRoot(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "docs")
	inside := filepath.Join(root, "report.docx")
	outside := filepath.Join(dir, "report.docx")
	if _, err := preservedOutputPath(root, inside, filepath.Join(dir, "html")); err != nil {
		t.Fatalf("valid input path rejected: %v", err)
	}
	if _, err := preservedOutputPath(root, outside, filepath.Join(dir, "html")); err == nil {
		t.Fatal("expected outside input to be rejected")
	}
}

func TestImageExportWritesRelativeDeduplicatedResources(t *testing.T) {
	dir := t.TempDir()
	input := imageFixture(t, dir, "images.docx")
	output := filepath.Join(dir, "nested", "result.html")
	assets := filepath.Join(dir, "custom-assets")
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"convert", input, "-o", output, "--image-dir", assets}, &stdout, &stderr); err != nil {
		t.Fatalf("convert: %v; %s", err, stderr.String())
	}
	html, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(html, []byte("../custom-assets/image-")) {
		t.Fatalf("HTML does not contain relative asset URL: %s", html)
	}
	entries, err := os.ReadDir(assets)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected one deduplicated resource, entries=%v err=%v", entries, err)
	}
	if bytes.Contains(html, []byte("data:image")) {
		t.Fatalf("image was embedded instead of exported")
	}
}

func TestImageExportKeepsDataURIDefault(t *testing.T) {
	dir := t.TempDir()
	input := imageFixture(t, dir, "images.docx")
	output := filepath.Join(dir, "output.html")
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"convert", input, "-o", output}, &stdout, &stderr); err != nil {
		t.Fatalf("convert: %v; %s", err, stderr.String())
	}
	html, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(html, []byte("data:image/png;base64,")) {
		t.Fatal("default conversion did not embed the image")
	}
	if _, err := os.Stat(filepath.Join(dir, "output_assets")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("default conversion created an asset directory: %v", err)
	}
}

func TestBatchImageExportIsolatedAndStrictFailureDoesNotWriteResources(t *testing.T) {
	dir := t.TempDir()
	inputA := imageFixture(t, dir, "a.docx")
	inputB := imageFixture(t, dir, "b.docx")
	assets := filepath.Join(dir, "assets")
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"convert", inputA, inputB, "--output-dir", filepath.Join(dir, "html"), "--image-dir", assets}, &stdout, &stderr); err != nil {
		t.Fatalf("batch: %v; %s", err, stderr.String())
	}
	for _, name := range []string{"a_assets", "b_assets"} {
		entries, err := os.ReadDir(filepath.Join(assets, name))
		if err != nil || len(entries) != 1 {
			t.Fatalf("%s resources: entries=%v err=%v", name, entries, err)
		}
	}

	// Strict mode must fail before publishing any extracted resource.
	bad := word.New()
	badSec := bad.AddSection()
	badSec.AddText("strict")
	badSec.AddImageBytes("bad.png", []byte("not an image"))
	badPath := filepath.Join(dir, "strict.docx")
	if err := bad.Save(badPath); err != nil {
		t.Fatal(err)
	}
	strictAssets := filepath.Join(dir, "strict-assets")
	if err := run(context.Background(), []string{"convert", badPath, "-o", filepath.Join(dir, "strict.html"), "--image-dir", strictAssets, "--strict"}, &stdout, &stderr); err == nil {
		t.Fatal("expected strict rendering failure")
	}
	if _, err := os.Stat(strictAssets); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("strict failure left resources: %v", err)
	}
}

func TestImageResourcesRemovedWhenHTMLCannotPublish(t *testing.T) {
	dir := t.TempDir()
	input := imageFixture(t, dir, "image.docx")
	output := filepath.Join(dir, "existing.html")
	if err := os.WriteFile(output, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	o := options{imageDir: filepath.Join(dir, "assets")}
	r := process(input, output, o, word.ReadOptions{}, false)
	if r.Error == "" {
		t.Fatal("expected existing HTML to reject publication")
	}
	entries, err := os.ReadDir(o.imageDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed HTML publication left image resources: entries=%v err=%v", entries, err)
	}
	b, err := os.ReadFile(output)
	if err != nil || string(b) != "original" {
		t.Fatalf("existing output changed: %q, %v", b, err)
	}
}

func TestRunHelpVersion(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := run(context.Background(), []string{"help"}, &out, &stderr); err != nil || !strings.Contains(out.String(), "Usage:") {
		t.Fatalf("help: %v %s", err, out.String())
	}
	out.Reset()
	if err := run(context.Background(), []string{"version"}, &out, &stderr); err != nil || !strings.Contains(out.String(), version) {
		t.Fatalf("version: %v %s", err, out.String())
	}
}

func TestRunUnknownCommandUsesUsageExitCode(t *testing.T) {
	var out, stderr bytes.Buffer
	err := run(context.Background(), []string{"nope"}, &out, &stderr)
	var ce *cliError
	if !errors.As(err, &ce) || ce.code != 2 {
		t.Fatalf("expected usage exit code 2, got %v", err)
	}
}

func TestConvertSingleAndNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	input := fixture(t, dir, "in.docx")
	output := filepath.Join(dir, "out.html")
	var out, stderr bytes.Buffer
	if err := run(context.Background(), []string{"convert", input, "-o", output}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(output)
	if err != nil || !bytes.Contains(b, []byte("CLI fixture")) {
		t.Fatalf("output missing content: %v", err)
	}
	if err := run(context.Background(), []string{"convert", input, "-o", output}, &out, &stderr); err == nil {
		t.Fatal("expected no-overwrite failure")
	}
	if err := run(context.Background(), []string{"convert", input, "-o", output, "--overwrite"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".goword-") {
			t.Fatalf("temporary file leaked: %s", e.Name())
		}
	}
}

func TestBatchAndInspectJSON(t *testing.T) {
	dir := t.TempDir()
	fixture(t, dir, "a.docx")
	fixture(t, dir, "b.docx")
	outdir := filepath.Join(dir, "html")
	var out, stderr bytes.Buffer
	if err := run(context.Background(), []string{"convert", dir, "--output-dir", outdir, "--jobs", "2"}, &out, &stderr); err != nil {
		t.Fatalf("batch: %v %s", err, stderr.String())
	}
	for _, name := range []string{"a.html", "b.html"} {
		if _, err := os.Stat(filepath.Join(outdir, name)); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if err := run(context.Background(), []string{"inspect", filepath.Join(dir, "*.docx"), "--json"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	var got summary
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Succeeded != 2 || got.Failed != 0 {
		t.Fatalf("summary: %#v", got)
	}
}

func TestBatchFailureSummaryAndDiagnostics(t *testing.T) {
	dir := t.TempDir()
	fixture(t, dir, "good.docx")
	bad := filepath.Join(dir, "bad.docx")
	if err := os.WriteFile(bad, []byte("not a zip"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	err := run(context.Background(), []string{"convert", dir, "--output-dir", filepath.Join(dir, "out"), "--diagnostics", "-"}, &out, &stderr)
	if err == nil {
		t.Fatal("expected batch conversion error")
	}
	var got summary
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("diagnostics JSON: %v; %s", err, out.String())
	}
	if got.Succeeded != 1 || got.Failed != 1 || len(got.Results) != 2 {
		t.Fatalf("unexpected report: %#v", got)
	}
}

func TestResourceBudgetRejected(t *testing.T) {
	dir := t.TempDir()
	input := fixture(t, dir, "in.docx")
	var out, stderr bytes.Buffer
	err := run(context.Background(), []string{"inspect", input, "--json", "--max-archive", "1"}, &out, &stderr)
	if err == nil {
		t.Fatal("expected archive budget failure")
	}
	var got summary
	if e := json.Unmarshal(out.Bytes(), &got); e != nil {
		t.Fatalf("report JSON: %v", e)
	}
	if got.Failed != 1 || !strings.Contains(got.Results[0].Error, "limit") {
		t.Fatalf("budget error missing: %#v", got)
	}
}

func TestAtomicFailurePreservesDestination(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "result.html")
	if err := os.WriteFile(p, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(p, []byte("replacement"), false); err == nil {
		t.Fatal("expected existing file rejection")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "original" {
		t.Fatalf("destination changed: %q", b)
	}
}

func TestValidateOutputsRejectsCollisionAndInputAlias(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.docx")
	_ = os.WriteFile(a, []byte("x"), 0600)
	if err := validateOutputs([]string{a, a}, []string{filepath.Join(dir, "x.html"), filepath.Join(dir, "x.html")}, true); err == nil {
		t.Fatal("expected collision")
	}
	if err := validateOutputs([]string{a}, []string{a}, true); err == nil {
		t.Fatal("expected alias rejection")
	}
}
