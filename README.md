# LZFC — Lightweight File Converter

LZFC is a lightweight, GUI-less file conversion utility for Windows 11 that
integrates directly into the native File Explorer right-click menu. You can
convert images and documents in place without opening a terminal, launching a
separate window, or overwriting existing files.

## Features

LZFC focuses on fast, offline conversions using native Windows 11 shell
integration and a minimal Go conversion engine.

- **Native Windows 11 menu:** Registers an `IExplorerCommand` shell extension
  with a Sparse MSIX Package so **File Convert** appears on the top-level
  context menu, not only under **Show more options**.
- **Context-aware targets:** Displays only valid target formats for the
  selected files and hides the current format.
- **Silent execution:** Runs conversions silently in the background with no
  console flash, dialog box, or GUI window.
- **Safe file handling:** Saves converted output in the same directory as the
  source file, preserves the original file, and creates unique names such as
  `image (1).jpg` instead of overwriting existing files.
- **Zero telemetry:** Performs all work locally with no network calls,
  analytics, or background daemons.

## Supported conversion matrix

LZFC converts within each format category and validates file headers before
writing output.

### Image formats

Raster-to-raster, SVG rasterization, and raster-to-SVG embedding are treated as
distinct operations.

| Source | Targets | Conversion behavior |
| --- | --- | --- |
| `PNG` | `JPG`, `SVG` | `JPG` flattens alpha transparency onto white; `SVG` wraps the validated bitmap in an SVG `<image>` container |
| `JPG` / `JPEG` | `PNG`, `SVG` | `PNG` decodes and re-encodes losslessly; `SVG` wraps the validated bitmap in an SVG `<image>` container |
| `SVG` | `PNG`, `JPG` | Rasterizes vector paths with `oksvg` and `rasterx` (`PNG` keeps transparency; `JPG` uses a white background) |

<!-- prettier-ignore -->
> [!NOTE]
> Converting a raster image (`PNG` or `JPG`) to `SVG` embeds the bitmap inside an
> SVG container with matching dimensions. It does not auto-trace pixels into
> editable vector paths.

### Document formats

Document conversions preserve text and paragraph breaks as accurately as
practical using pure-Go parsers and writers.

| Source | Targets | Conversion behavior |
| --- | --- | --- |
| `TXT` | `PDF`, `DOCX` | Reads UTF-8 and UTF-16 BOM text; writes paged `PDF` or OOXML `DOCX` |
| `DOCX` | `TXT`, `PDF` | Extracts paragraphs, tabs, and line breaks from `word/document.xml` |
| `PDF` | `TXT`, `DOCX` | Extracts embedded text per page and reconstructs reading order |

<!-- prettier-ignore -->
> [!NOTE]
> `PDF` text extraction works on text-based PDFs. Scanned or image-only PDFs
> require OCR and aren't supported, and complex multi-column layouts simplify to
> linear paragraphs.

## Installation

You can install LZFC for the current user from PowerShell:

```powershell
iwr -useb https://raw.githubusercontent.com/lizzardsh/lzfc-file-converter/main/install.ps1 | iex
```

The installer detects your Windows build and architecture (`amd64` or `arm64`),
downloads the release archive and `SHA256SUMS.txt`, verifies the SHA256
checksum before extracting, installs into `%LOCALAPPDATA%\LZFC`, and registers
the File Explorer context menu.

<!-- prettier-ignore -->
> [!IMPORTANT]
> Windows 11 requires package identity and a trusted signature for top-level
> modern context menu extensions. If Windows Developer Mode is enabled, LZFC
> registers without elevation. Otherwise, `install.ps1` requests a one-time
> UAC prompt to trust the release certificate in
> `Cert:\LocalMachine\TrustedPeople`. If you decline elevation, LZFC falls back
> to per-user registration under **Show more options**.

## Usage

After installation, right-click one or more supported files in File Explorer to
open the **File Convert** submenu.

1. Right-click a supported file, such as `photo.png` or `notes.txt`.
2. Hover over **File Convert** in the Windows 11 context menu.
3. Click a valid target format, such as **JPG** or **PDF**.
4. Wait a moment for the converted file to appear next to the original file.

### Screenshots

Placeholder screenshots below show where visual documentation belongs before a
public release.

- `docs/images/context-menu-image.png` — Right-clicking a `.png` file showing
  `File Convert` → `JPG`, `SVG`.
- `docs/images/context-menu-docs.png` — Right-clicking a `.txt` file showing
  `File Convert` → `PDF`, `DOCX`.

### Command-line usage

LZFC also provides a CLI for scripting and diagnostics.

```powershell
lzfc convert --to jpg photo.png
lzfc targets photo.png
lzfc version
```

## Uninstallation

You can uninstall LZFC cleanly from PowerShell without touching your documents
or converted files.

```powershell
iwr -useb https://raw.githubusercontent.com/lizzardsh/lzfc-file-converter/main/uninstall.ps1 | iex
```

The uninstaller removes the Sparse MSIX package registration, deletes per-user
`HKCU` registry entries, removes `%LOCALAPPDATA%\LZFC` from your user `PATH`,
and deletes the `%LOCALAPPDATA%\LZFC` application folder.

## Architecture

LZFC separates Windows Shell COM hosting from the Go conversion engine. Read
[the architecture guide](docs/architecture.md) for details on `IExplorerCommand`,
Sparse MSIX packaging, and converter registration.

```text
lzfc/
├── cmd/lzfc/                 CLI and silent background runner
├── internal/
│   ├── common/               Format matrix and collision-safe paths
│   ├── converter/            Converter registry and pipeline
│   │   ├── image/            PNG, JPG, and SVG converters
│   │   └── docs/             TXT, PDF, and DOCX converters
│   └── shell/
│       ├── native/           C++17 IExplorerCommand COM DLL
│       └── sparse/           Sparse MSIX manifest and icons
├── scripts/                  Release packaging script
├── docs/                     Architecture documentation
├── install.ps1               User-level PowerShell installer
└── uninstall.ps1             Clean PowerShell uninstaller
```

## Building from source

Building the full Windows package requires Go 1.24+, CMake, Visual Studio C++
build tools (or WinLibs `g++` for `amd64`), and the Windows 10/11 SDK
(`makeappx.exe` and `signtool.exe`).

```powershell
go test -v ./...
./scripts/build-release.ps1 -Version 0.1.0 -Arch amd64
```

Every commit pushed to GitHub triggers [the CI workflow](.github/workflows/ci.yml)
to run tests and upload `lzfc-windows-amd64` and `lzfc-windows-arm64` build
artifacts. Pushing a `v*` tag triggers [the release workflow](.github/workflows/release.yml)
to publish a GitHub Release with `SHA256SUMS.txt`.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) before
opening a pull request.

## License

LZFC is licensed under the [MIT License](LICENSE).
