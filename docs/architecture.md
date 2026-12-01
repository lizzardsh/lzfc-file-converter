# LZFC architecture

LZFC pairs a minimal native Windows COM shell extension (`lzfc_shell.dll`) with
a pure-Go conversion binary (`lzfc.exe`). This split keeps File Explorer stable
while keeping all file parsing, conversion logic, and tests in Go.

## Windows 11 context menu integration

Windows 11 renders the modern top-level right-click menu through
`Windows.UI.FileExplorer.dll`. Classic registry-only `IContextMenu` handlers are
routed to the legacy **Show more options** submenu.

To appear on the primary Windows 11 context menu, LZFC uses three components:

1. **Native COM DLL (`lzfc_shell.dll`):** Implements `IExplorerCommand`,
   `IEnumExplorerCommand`, and `IObjectWithSite` in C++17 without external
   runtime dependencies.
2. **Sparse MSIX package (`lzfc.msix`):** Grants package identity through
   `uap10:AllowExternalContent` and binds `.png`, `.jpg`, `.jpeg`, `.svg`,
   `.txt`, `.pdf`, and `.docx` files via `windows.fileExplorerContextMenus` and
   `windows.comServer` (`SurrogateServer`).
3. **External Go runner (`lzfc.exe`):** Sits beside `lzfc_shell.dll` in
   `%LOCALAPPDATA%\LZFC` and executes conversions when invoked.

<!-- prettier-ignore -->
> [!NOTE]
> The Windows 11 modern context menu renderer supports one level of cascading
> submenus. LZFC therefore places valid target formats directly inside the
> **File Convert** submenu and hides invalid or matching formats dynamically.

## Selection and execution flow

Every menu query stays fast on the Explorer UI thread by checking file
extensions only and deferring file I/O until click time.

1. When you right-click one or more files, File Explorer calls
   `LzfcRootCommand::GetState` with `IShellItemArray`.
2. `LzfcRootCommand` checks that every selected item is a filesystem file in the
   same format category with at least one common target format. Otherwise, it
   returns `ECS_HIDDEN`.
3. When you open **File Convert**, `EnumSubCommands` returns child
   `LzfcTargetCommand` items. Each child's `GetState` returns `ECS_ENABLED` only
   when that target differs from every selected file's source format and belongs
   to the same category.
4. When you click a target format, `LzfcTargetCommand::Invoke` launches
   `lzfc.exe convert --to <format> ...` using `CreateProcessW` with
   `CREATE_NO_WINDOW | DETACHED_PROCESS`, preventing any terminal window flash.

## Conversion engine design

The Go conversion engine uses a central registry in `internal/converter` keyed
by normalized `(source, target)` pairs.

- **`internal/common/formats.go`:** Normalizes extensions (mapping `.jpeg` to
  `jpg`), defines format categories, and computes valid targets.
- **`internal/common/paths.go`:** Uses `os.O_CREATE|os.O_EXCL` to allocate
  collision-safe output paths in the source directory (`name.ext`,
  `name (1).ext`, `name (2).ext`).
- **`internal/converter/converter.go`:** Validates source regularity and target
  compatibility, runs the registered handler, and removes any partial output if
  conversion or closing fails.
- **`internal/converter/image/`:** Handles `PNG` ↔ `JPG` via Go's standard
  library (compositing alpha onto white for `JPG`), `SVG` rasterization via
  `oksvg` and `rasterx`, and raster-in-SVG embedding.
- **`internal/converter/docs/`:** Handles `TXT` (UTF-8 and UTF-16 BOM), OOXML
  `DOCX` via `archive/zip` and `encoding/xml`, `PDF` generation via
  `go-pdf/fpdf`, and `PDF` text extraction via `dslipak/pdf`.

## Installer and fallback strategy

`install.ps1` downloads architecture-matched release artifacts, verifies them
against `SHA256SUMS.txt`, and installs into `%LOCALAPPDATA%\LZFC`.

For shell registration on Windows 11:

- If Windows Developer Mode is active, `install.ps1` registers `AppxManifest.xml`
  directly via `Add-AppxPackage -Register -ExternalLocation` without elevation.
- Otherwise, `install.ps1` registers the signed `lzfc.msix` sparse package once
  the release certificate is trusted in `Cert:\LocalMachine\TrustedPeople`.
- If elevation is unavailable or declined, `install.ps1` calls
  `lzfc.exe register-classic` to write per-user `HKCU` entries for **Show more
  options**.
