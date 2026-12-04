package main

import (
	"bytes"
	"context"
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

func TestParseOptions(t *testing.T) {
	o, inputs, err := parseOptions([]string{"--revision", "markup", "--jobs", "2", "in.docx"}, false)
	if err != nil || o.jobs != 2 || o.revision != "markup" || len(inputs) != 1 {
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
