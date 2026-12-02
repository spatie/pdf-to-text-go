// Package pdftotext extracts text from PDFs using Poppler or Xpdf's pdftotext.
package pdftotext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var (
	// ErrBinaryNotFound means automatic discovery found no executable.
	ErrBinaryNotFound = errors.New("pdftotext binary not found or not executable")
	// ErrPDFNotFound means the input could not be opened as a regular file.
	ErrPDFNotFound = errors.New("could not read PDF")
)

// ExtractionError reports a failure to start or finish the converter.
// Err unwraps to the process error or context cancellation or deadline error.
// Stderr contains the converter's diagnostic output, without adding its arguments.
type ExtractionError struct {
	Err    error
	Stderr string
}

func (e *ExtractionError) Error() string {
	return fmt.Sprintf("could not extract text: %v", e.Err)
}

func (e *ExtractionError) Unwrap() error { return e.Err }

// Converter holds reusable extraction settings. Do not change settings while
// Text is running. Concurrent calls to Text are safe if Configure is safe.
type Converter struct {
	// Binary is an executable path or command name. Empty enables discovery.
	Binary string
	// Timeout limits each conversion. Zero disables it. New defaults to 60 seconds.
	Timeout time.Duration
	// Configure customizes the command before execution, for example Dir or Env.
	// Output streams are captured by Text and stdin is closed after this hook.
	// Keep the command's context cancellation fields to preserve timeout handling.
	Configure func(*exec.Cmd) error
	options   []string
}

// New returns a converter with automatic binary discovery and a 60-second timeout.
func New() *Converter { return &Converter{Timeout: time.Minute} }

// SetOptions replaces all options. A leading hyphen is optional. Each option
// is trimmed like PHP trim and split at its first ASCII space only.
func (c *Converter) SetOptions(options ...string) *Converter {
	c.options = nil
	return c.AddOptions(options...)
}

// AddOptions appends options without replacing previous options.
// Values containing spaces, quotes or shell metacharacters remain literal.
func (c *Converter) AddOptions(options ...string) *Converter {
	for _, option := range options {
		option = strings.Trim(option, " \t\n\r\x00\x0b")
		flag, value, found := strings.Cut(option, " ")
		if !strings.HasPrefix(flag, "-") {
			flag = "-" + flag
		}
		c.options = append(c.options, flag)
		if found {
			c.options = append(c.options, value)
		}
	}
	return c
}

// GetText extracts text using default settings. Use New for customization.
func GetText(ctx context.Context, pdf string) (string, error) {
	return New().Text(ctx, pdf)
}

// Text extracts text without invoking a shell. It trims only PHP's ASCII edge
// whitespace and NUL, preserving interior whitespace and non-UTF-8 output bytes.
// Input paths become absolute before Configure runs, so changing Dir is safe
// and filenames beginning with a hyphen cannot be interpreted as options.
func (c *Converter) Text(ctx context.Context, pdf string) (string, error) {
	if c.Timeout < 0 {
		return "", errors.New("pdftotext timeout must not be negative")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	path, err := filepath.Abs(pdf)
	if err != nil {
		return "", fmt.Errorf("%w %q: %w", ErrPDFNotFound, pdf, err)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("%w %q: %w", ErrPDFNotFound, pdf, err)
	}
	info, err := file.Stat()
	file.Close()
	if err != nil {
		return "", fmt.Errorf("%w %q: %w", ErrPDFNotFound, pdf, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w %q: not a regular file", ErrPDFNotFound, pdf)
	}
	binary := c.Binary
	if binary == "" {
		binary, err = findBinary()
		if err != nil {
			return "", err
		}
	}
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}
	args := append(append([]string(nil), c.options...), path, "-")
	cmd := exec.CommandContext(ctx, binary, args...)
	// Bound waits for inherited output pipes after a custom binary exits or dies.
	cmd.WaitDelay = time.Second
	if c.Configure != nil {
		if err := c.Configure(cmd); err != nil {
			return "", fmt.Errorf("configure pdftotext: %w", err)
		}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdin = nil
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return "", &ExtractionError{Err: err, Stderr: stderr.String()}
	}
	return string(bytes.Trim(stdout.Bytes(), " \t\n\r\x00\x0b\x0c")), nil
}

func findBinary() (string, error) {
	for _, path := range []string{
		"/usr/bin/pdftotext",
		"/usr/local/bin/pdftotext",
		"/opt/homebrew/bin/pdftotext",
		"/opt/local/bin/pdftotext",
		`C:\Program Files\xpdf-tools-win\bin64\pdftotext.exe`,
		"pdftotext",
	} {
		if binary, err := exec.LookPath(path); err == nil {
			return binary, nil
		}
	}
	return "", ErrBinaryNotFound
}
