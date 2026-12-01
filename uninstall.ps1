<#
.SYNOPSIS
    Uninstalls LZFC (Lightweight File Converter) cleanly without touching user files.
.EXAMPLE
    iwr -useb https://raw.githubusercontent.com/lizzardsh/lzfc-file-converter/main/uninstall.ps1 | iex
#>
[CmdletBinding()]
param(
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "LZFC")
)

$ErrorActionPreference = "Stop"

Write-Host "Uninstalling LZFC..." -ForegroundColor Cyan

# 1. Remove Windows 11 Sparse Package registration (if present).
$pkg = Get-AppxPackage -Name "LZFC.FileConverter" -ErrorAction SilentlyContinue
if ($pkg) {
    $pkg | Remove-AppxPackage -ErrorAction SilentlyContinue
    Write-Host "Removed Windows 11 Sparse Package registration."
}

# 2. Remove per-user classic HKCU shell registrations (if present).
$exe = Join-Path $InstallDir "lzfc.exe"
if (Test-Path $exe) {
    & $exe unregister-classic 2>$null
} else {
    $clsid = "{7D4B9E2A-3C1F-4B8A-9E6D-2A7F5C1B8E40}"
    Remove-Item -Path "HKCU:\Software\Classes\CLSID\$clsid" -Recurse -Force -ErrorAction SilentlyContinue
    foreach ($ext in @(".png", ".jpg", ".jpeg", ".svg", ".txt", ".pdf", ".docx")) {
        Remove-Item -Path "HKCU:\Software\Classes\SystemFileAssociations\$ext\shell\LZFC" -Recurse -Force -ErrorAction SilentlyContinue
    }
}

# 3. Clean up User PATH entry.
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath) {
    $filtered = ($userPath -split ";" | Where-Object { $_ -ne "" -and $_.TrimEnd("\") -ne $InstallDir.TrimEnd("\") }) -join ";"
    if ($filtered -ne $userPath) {
        [Environment]::SetEnvironmentVariable("Path", $filtered, "User")
        Write-Host "Cleaned up User PATH."
    }
}

# 4. Remove application files only (never touches user documents or converted files).
if (Test-Path $InstallDir) {
    Start-Sleep -Milliseconds 500
    try {
        Remove-Item -Path $InstallDir -Recurse -Force
        Write-Host "Removed $InstallDir."
    } catch {
        Write-Warning "Some files in '$InstallDir' are currently held by File Explorer. Restart Explorer (or sign out/in) and delete '$InstallDir'."
    }
}

Write-Host "LZFC uninstalled." -ForegroundColor Green
