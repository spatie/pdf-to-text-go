# Extract text from a PDF

[![Latest version](https://img.shields.io/github/v/release/spatie/pdf-to-text-go?style=flat-square)](https://github.com/spatie/pdf-to-text-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/pdf-to-text-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/pdf-to-text-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/pdf-to-text-go.svg)](https://pkg.go.dev/github.com/spatie/pdf-to-text-go)

This package extracts text from a PDF using the installed Poppler or Xpdf `pdftotext` program.

```go
func readPDF(ctx context.Context) (string, error) {
    return pdftotext.GetText(ctx, "book.pdf")
}
```

## Support us

[<img src="https://spatie.be/github-ad-image/pdf-to-text-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/pdf-to-text-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Requirements

Requires Go 1.27 or newer and the `pdftotext` binary. Check your installation with `which pdftotext` on Linux or macOS, or `where.exe pdftotext` on Windows.

Install it with `apt-get install poppler-utils` on Ubuntu or Debian, `brew install poppler` on macOS, or `yum install poppler-utils` on RedHat, CentOS, Rocky Linux or Fedora. Windows users can install the [Xpdf command line tools](https://www.xpdfreader.com/download.html) or Poppler.

## Installation

You can install the package with Go:

```sh
go get github.com/spatie/pdf-to-text-go@v0.1.1
```

## Usage

Extracting text from a PDF is easy:

```go
import (
    "context"
    "log"

    pdftotext "github.com/spatie/pdf-to-text-go"
)

func printPDF(ctx context.Context) error {
    text, err := pdftotext.New().
        SetOptions("layout", "r 96").AddOptions("f 1").
        Text(ctx, "book.pdf")
    if err != nil {
        return err
    }
    log.Print(text)
    return nil
}
```

Or easier:

```go
func readPDF(ctx context.Context) (string, error) {
    return pdftotext.GetText(ctx, "book.pdf")
}
```

Set `converter.Binary` if `pdftotext` is installed at a custom path. Successive calls to `SetOptions` overwrite previous options. Use `AddOptions` to add options instead.

See the [documentation](https://spatie.be/docs/pdf-to-text-go/v1/introduction) for options, passwords, timeouts, process customization and errors. Documentation sources are also available in [docs](docs/introduction.md).

## Testing

```sh
go vet ./...
staticcheck ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [Original PHP package](https://github.com/spatie/pdf-to-text)
- [Rust reference port](https://github.com/spatie/pdf-to-text-rust)
- [All Contributors](https://github.com/spatie/pdf-to-text-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
