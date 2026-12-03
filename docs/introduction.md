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

Import `context` and `pdftotext "github.com/spatie/pdf-to-text-go"`.

Behind the scenes this package uses the installed Poppler or Xpdf `pdftotext` binary.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
