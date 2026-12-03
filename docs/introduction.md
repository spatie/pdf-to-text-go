---
title: Introduction
weight: 1
---

This package extracts text from a PDF.

```go
func readPDF(ctx context.Context) (string, error) {
    return pdftotext.GetText(ctx, "book.pdf")
}
```

Import `context` and `pdftotext "github.com/spatie/pdf-to-text-go"`. The function returns both the text and any extraction error to its caller.

Behind the scenes this package uses the installed Poppler or Xpdf `pdftotext` binary. It does not parse PDFs itself and has no Go module dependencies.

This is the Go port of [spatie/pdf-to-text](https://github.com/spatie/pdf-to-text). The PHP package keeps its documentation in its README, so these pages follow its Requirements, Installation and Usage sections. Binary discovery, options, timeouts and native process customization are supported. Use contexts and returned errors instead of PHP exceptions. A converter receives its input file on each call rather than storing it with `setPdf`.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
