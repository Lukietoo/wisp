package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRendersAPNGOfTheRequestedSize(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x.png")
	var stdout bytes.Buffer
	args := []string{"-seed", "7", "-w", "64", "-h", "40", "-frames", "20", "-palette", "ember", "-o", out}
	if err := run(args, &stdout, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 64 || b.Dy() != 40 {
		t.Fatalf("got %v, want 64×40", b)
	}
	if !strings.Contains(stdout.String(), "palette=ember") {
		t.Fatalf("summary line: %q", stdout.String())
	}
}

func TestSameSeedSameFile(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.png", "b.png"} {
		args := []string{"-seed", "3", "-w", "48", "-h", "32", "-frames", "15", "-o", filepath.Join(dir, name)}
		if err := run(args, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
	}
	a, _ := os.ReadFile(filepath.Join(dir, "a.png"))
	b, _ := os.ReadFile(filepath.Join(dir, "b.png"))
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Fatal("the same seed and flags gave different files")
	}
}

func TestRejectsBadFlagsWithoutWritingAFile(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-palette", "Ember"}, "unknown palette"},
		{[]string{"-w", "0"}, "out of range"},
		{[]string{"-h", "-5"}, "out of range"},
		{[]string{"-w", "100000", "-h", "100000"}, "out of range"},
		{[]string{"-frames", "-1"}, "negative"},
		{[]string{"-mirror", "3"}, "-mirror"},
		{[]string{"-w", "10", "stray"}, "unexpected argument"},
	} {
		out := filepath.Join(t.TempDir(), "x.png")
		err := run(append(tc.args, "-o", out), &bytes.Buffer{}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: got error %v, want one containing %q", tc.args, err, tc.want)
		}
		if _, statErr := os.Stat(out); statErr == nil {
			t.Errorf("%v: wrote a file anyway", tc.args)
		}
	}
}

func TestReportsAnUnwritableOutput(t *testing.T) {
	out := filepath.Join(t.TempDir(), "missing", "x.png")
	if err := run([]string{"-w", "8", "-h", "8", "-frames", "1", "-o", out}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}
