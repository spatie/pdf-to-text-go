# Changelog

## v0.1.1

- Remove a duplicate PDF fixture whose apostrophe-containing filename is not allowed in Go module archives. Apostrophes in input paths remain supported and tested using a runtime fixture.
- Use this version instead of v0.1.0, which Go module proxies cannot download because of that filename. The original release tag is unchanged.

## v0.1.0

- Initial Go port of `spatie/pdf-to-text` using Poppler or Xpdf.
- Supports binary discovery, custom binary paths, replacing and appending options, passwords, timeouts and native command customization.
- Includes context cancellation, typed errors, concurrent extraction from configured converters, PHP-compatible output trimming and arbitrary output encodings.
- Includes documentation, original PDF fixtures and cross-platform tests.
