---
title: Usage
weight: 3
---

Extracting text from a PDF is easy:

```go
func readPDF(ctx context.Context) (string, error) {
    return pdftotext.New().Text(ctx, "book.pdf")
}
```

Or easier:

```go
func readPDF(ctx context.Context) (string, error) {
    return pdftotext.GetText(ctx, "book.pdf")
}
```

Import `context` and `pdftotext "github.com/spatie/pdf-to-text-go"`.

By default the package searches common installation locations, then PATH, for the `pdftotext` command.

If the binary is located elsewhere, set its path:

```go
func readPDF(ctx context.Context) (string, error) {
    converter := pdftotext.New()
    converter.Binary = "/custom/path/to/pdftotext"
    return converter.Text(ctx, "book.pdf")
}
```

Sometimes you may want to use [pdftotext options](https://linux.die.net/man/1/pdftotext). To do so, use `SetOptions`:

```go
func readTable(ctx context.Context) (string, error) {
    return pdftotext.New().
        SetOptions("layout", "r 96").
        Text(ctx, "table.pdf")
}
```

For a password-protected PDF:

```go
func readProtectedPDF(ctx context.Context) (string, error) {
    return pdftotext.New().
        SetOptions("opw myP1$$Word").
        Text(ctx, "book.pdf")
}
```

Use `upw` for a user password. Pass options from trusted application code and do not add shell quotes. Passwords are passed to the binary as process arguments.

Successive calls to `SetOptions` overwrite options passed in during previous calls.

If you need to make multiple calls to add options, for example to pass default options when creating the converter and context-specific options elsewhere, use `AddOptions`:

```go
func readFirstPage(ctx context.Context) (string, error) {
    return pdftotext.New().SetOptions("layout", "r 96").
        AddOptions("f 1", "l 1").Text(ctx, "table.pdf")
}
```

## Timeouts and process customization

You can change the default 60-second timeout and customize the command before it runs:

```go
func readPDF(ctx context.Context) (string, error) {
    converter := pdftotext.New()
    converter.Timeout = 120 * time.Second
    converter.Configure = func(cmd *exec.Cmd) error {
        cmd.Dir = "/working/directory"
        cmd.Env = append(cmd.Environ(), "LC_ALL=C")
        return nil
    }
    return converter.Text(ctx, "book.pdf")
}
```

Import `os/exec` and `time` for this example. Set `Timeout` to zero to disable it. The caller's context still controls cancellation. `Configure` can return an error to stop extraction, but should not start the command itself.
