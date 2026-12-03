# PDF fixtures

The original PDFs come from the MIT-licensed [spatie/pdf-to-text](https://github.com/spatie/pdf-to-text) package at revision `c732f153c299ef23d9e44dc953c55e31e24e57aa`.

The PHP fixture containing an apostrophe in its filename is omitted because Go module archives reject that character. The process customization test creates its own input filename with an apostrophe at runtime.

`encrypted.pdf` comes from [spatie/pdf-to-text-rust](https://github.com/spatie/pdf-to-text-rust) at revision `6e71d09c88ded5a8aae1f5a08c4d7a422ade5e72`. It is a derivative of `dummy.pdf`, generated there with qpdf for password tests. Its public test user password is `user ' $; secret` and its owner password is `myP1$$Word`. These are fixture data, not credentials.
