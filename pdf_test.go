package pdftotext_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	pdftotext "github.com/spatie/pdf-to-text-go"
)

func TestExtractText(t *testing.T) {
	for _, name := range []string{"dummy.pdf", "dummy with spaces in its name.pdf", "dummy's_file.pdf"} {
		t.Run(name, func(t *testing.T) {
			text, err := pdftotext.GetText(t.Context(), filepath.Join("testdata", name))
			if err != nil || text != "This is a dummy PDF" {
				t.Fatalf("text = %q, error = %v", text, err)
			}
		})
	}
}

func TestOptions(t *testing.T) {
	for _, options := range [][]string{
		{"layout", "f 1"}, {"-layout", "-f 1"}, {"-layout", "f 1"},
		{" \t-layout\r\n", "\x00f 1\x0b"},
	} {
		text, err := pdftotext.New().SetOptions(options...).Text(t.Context(), "testdata/scoreboard.pdf")
		if err != nil || !strings.Contains(text, "Charleroi 50      28     13 11 4") {
			t.Fatalf("options %q: text = %q, error = %v", options, text, err)
		}
	}
	c := pdftotext.New().SetOptions("invalid").SetOptions("layout", "f 2").AddOptions("l 2")
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			text, err := c.Text(t.Context(), "testdata/multi_page.pdf")
			if err != nil || !strings.Contains(text, "This is page 2") || strings.Contains(text, "This is page 1") || strings.Contains(text, "This is page 3") {
				t.Errorf("selected page: text = %q, error = %v", text, err)
			}
		})
	}
	wg.Wait()
}

func TestPasswords(t *testing.T) {
	for _, password := range []string{"upw user ' $; secret", "opw myP1$$Word"} {
		text, err := pdftotext.New().SetOptions(password).Text(t.Context(), "testdata/encrypted.pdf")
		if err != nil || text != "This is a dummy PDF" {
			t.Fatalf("password extraction: text = %q, error = %v", text, err)
		}
	}
	_, err := pdftotext.GetText(t.Context(), "testdata/encrypted.pdf")
	var extraction *pdftotext.ExtractionError
	if !errors.As(err, &extraction) || extraction.Stderr == "" {
		t.Fatalf("expected password failure with diagnostics, got %v", err)
	}
}

func TestCustomBinaryAndProcess(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile("testdata/dummy.pdf")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "-résumé ' $(not-a-command).pdf")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	// A relative, hyphen-prefixed input must survive a working directory change.
	t.Chdir(dir)
	c := pdftotext.New()
	c.Binary = "pdftotext"
	c.Timeout = 0
	c.Configure = func(cmd *exec.Cmd) error {
		cmd.Dir = t.TempDir()
		cmd.Env = append(cmd.Environ(), "LC_ALL=C")
		return nil
	}
	text, err := c.Text(t.Context(), filepath.Base(path))
	if err != nil || text != "This is a dummy PDF" {
		t.Fatalf("text = %q, error = %v", text, err)
	}
	want := errors.New("custom configuration failed")
	c.Configure = func(*exec.Cmd) error { return want }
	if _, err := c.Text(t.Context(), path); !errors.Is(err, want) {
		t.Fatalf("configuration error = %v", err)
	}
}

func TestFailures(t *testing.T) {
	for _, path := range []string{"testdata/missing.pdf", "testdata", ""} {
		if _, err := pdftotext.GetText(t.Context(), path); !errors.Is(err, pdftotext.ErrPDFNotFound) {
			t.Errorf("input %q: expected ErrPDFNotFound, got %v", path, err)
		}
	}
	c := pdftotext.New()
	c.Binary = filepath.Join(t.TempDir(), "missing-converter")
	_, err := c.Text(t.Context(), "testdata/dummy.pdf")
	var extraction *pdftotext.ExtractionError
	if !errors.As(err, &extraction) || (!errors.Is(err, os.ErrNotExist) && !errors.Is(err, exec.ErrNotFound)) {
		t.Fatalf("expected wrapped binary failure, got %v", err)
	}
	c = pdftotext.New().SetOptions("foo", "opw do-not-log-this")
	_, err = c.Text(t.Context(), "testdata/dummy.pdf")
	var exit *exec.ExitError
	if !errors.As(err, &extraction) || !errors.As(err, &exit) || exit.ExitCode() == 0 || extraction.Stderr == "" || strings.Contains(err.Error(), "do-not-log-this") {
		t.Fatalf("expected unsuccessful exit and diagnostics without arguments, got %v", err)
	}
	path := filepath.Join(t.TempDir(), "invalid.pdf")
	if err := os.WriteFile(path, []byte("not a PDF"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := pdftotext.GetText(t.Context(), path); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected invalid PDF exit status 1, got %v", err)
	}
	c.Timeout = -time.Second
	if _, err := c.Text(t.Context(), "testdata/dummy.pdf"); err == nil {
		t.Fatal("negative timeout accepted")
	}
}

func TestCancellation(t *testing.T) {
	for _, converterTimeout := range []bool{false, true} {
		c := helperConverter(t, "sleep")
		ctx := t.Context()
		if converterTimeout {
			c.Timeout = 100 * time.Millisecond
		} else {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
			defer cancel()
			c.Timeout = 0
		}
		start := time.Now()
		_, err := c.Text(ctx, "testdata/dummy.pdf")
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 3*time.Second {
			t.Fatalf("expected prompt deadline failure, got %v after %v", err, time.Since(start))
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := pdftotext.GetText(ctx, "testdata/dummy.pdf"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

func TestOutputBytes(t *testing.T) {
	c := helperConverter(t, "output")
	text, err := c.Text(t.Context(), "testdata/dummy.pdf")
	want := "\u00a0" + strings.Repeat("A", 200000) + "\nB\x0cC\xff\x1c"
	if err != nil || text != want {
		t.Fatalf("output length = %d, want %d, error = %v", len(text), len(want), err)
	}
	for _, mode := range []string{"empty", "whitespace"} {
		text, err := helperConverter(t, mode).Text(t.Context(), "testdata/dummy.pdf")
		if err != nil || text != "" {
			t.Fatalf("%s: text = %q, error = %v", mode, text, err)
		}
	}
}

func helperConverter(t *testing.T, mode string) *pdftotext.Converter {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := pdftotext.New()
	c.Binary = executable
	c.Configure = func(cmd *exec.Cmd) error {
		cmd.Args = []string{executable, "-test.run=^TestConverterProcess$"}
		cmd.Env = append(cmd.Environ(), "PDF_TO_TEXT_HELPER="+mode, "GORACE=atexit_sleep_ms=0")
		return nil
	}
	return c
}

func TestConverterProcess(t *testing.T) {
	mode := os.Getenv("PDF_TO_TEXT_HELPER")
	if mode == "" {
		return
	}
	switch mode {
	case "sleep":
		time.Sleep(30 * time.Second)
	case "output":
		fmt.Fprint(os.Stderr, strings.Repeat("E", 200000))
		fmt.Fprint(os.Stdout, " \t\n\r\x00\x0b\x0c\u00a0"+strings.Repeat("A", 200000)+"\nB\x0cC\xff\x1c\x0c\x00\n ")
	case "whitespace":
		fmt.Fprint(os.Stdout, " \t\n\r\x00\x0b\x0c")
	}
	os.Exit(0)
}

func ExampleGetText() {
	text, err := pdftotext.GetText(context.Background(), "testdata/dummy.pdf")
	if err != nil {
		panic(err)
	}
	fmt.Println(text)
	// Output: This is a dummy PDF
}

func ExampleConverter_Text() {
	converter := pdftotext.New().SetOptions("layout", "f 2").AddOptions("l 2")
	text, err := converter.Text(context.Background(), "testdata/multi_page.pdf")
	if err != nil {
		panic(err)
	}
	fmt.Println(text)
	// Output: This is page 2
}
