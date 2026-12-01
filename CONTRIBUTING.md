# Contributing to LZFC

Thank you for your interest in contributing to LZFC. This guide explains how
to set up your environment, follow project standards, and submit changes.

## Development prerequisites

To run tests and build LZFC on Windows 11, install the following tools.

- **Go 1.24 or newer:** Used for `lzfc.exe` and the conversion engine.
- **CMake and Visual Studio Build Tools (C++17):** Used to compile
  `lzfc_shell.dll`.
- **Windows 10/11 SDK:** Provides `makeappx.exe` and `signtool.exe` for Sparse
  MSIX packaging.

## Running tests

Run the Go test suite from the repository root before submitting changes.

```powershell
go vet ./...
go test -v ./...
```

## Adding a new converter

LZFC isolates each format family under `internal/converter/` so you can add new
formats without modifying unrelated code.

1. Add the format name and valid conversion targets to
   `internal/common/formats.go`.
2. Register the new conversion handler inside `init()` in a file under
   `internal/converter/image/` or `internal/converter/docs/`.
3. Update `internal/shell/register.go`, `internal/shell/sparse/AppxManifest.xml`,
   `uninstall.ps1`, and `internal/shell/native/ExplorerCommand.cpp` if adding a
   new file extension.
4. Add round-trip and invalid-input tests covering the new format.
5. Update the supported conversion matrix in `README.md`.

## Code and documentation standards

All contributions must keep dependencies minimal, avoid blocking calls on the
Explorer UI thread, and never overwrite user files. Follow these guidelines when
preparing your pull request.

- Keep Go code formatted with `gofmt` and free of `go vet` warnings.
- Never silently rename extensions or misrepresent lossy conversions as lossless
  or vector-traced output.
- Verify that failed conversions clean up partial output files.
- Keep documentation honest about limitations and tested behavior.

## Submitting a pull request

Create a feature branch from `main`, verify that tests pass, and open a pull
request describing the problem solved and how you tested it.
