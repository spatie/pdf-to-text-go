---
title: Installation and setup
weight: 2
---

## Requirements

Requires Go 1.27 or newer.

Behind the scenes this package uses [pdftotext](https://en.wikipedia.org/wiki/Pdftotext). You can verify if the binary is installed on your system using this command:

```sh
which pdftotext
```

On Windows use `where.exe pdftotext` instead. If it is installed, this returns the path to the binary.

To install the binary on Ubuntu or Debian:

```sh
apt-get install poppler-utils
```

On a Mac you can install the binary using brew:

```sh
brew install poppler
```

If you're on RedHat, CentOS, Rocky Linux or Fedora:

```sh
yum install poppler-utils
```

If you're on Windows you can download the [Xpdf command line tools](https://www.xpdfreader.com/download.html) and store their contents at `C:\Program Files\xpdf-tools-win`. The executable should be `C:\Program Files\xpdf-tools-win\bin64\pdftotext.exe`. Alternatively, install Poppler and add the directory containing `pdftotext.exe` to PATH.

## Installation

You can install the package with Go:

```sh
go get github.com/spatie/pdf-to-text-go@v0.1.1
```

The import path is `github.com/spatie/pdf-to-text-go` and the package name is `pdftotext`. No Laravel dependency or service registration is required.

Continue with [usage](usage.md).
