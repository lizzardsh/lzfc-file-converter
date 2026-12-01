<#
.SYNOPSIS
    Installs LZFC (Lightweight File Converter) for the current user on Windows 11.
.EXAMPLE
    iwr -useb https://raw.githubusercontent.com/lizzardsh/lzfc-file-converter/main/install.ps1 | iex
#>
[CmdletBinding()]
param(
    [string]$RepoOwner = $(if ($env:LZFC_REPO_OWNER) { $env:LZFC_REPO_OWNER } else { "lizzardsh" }),
    [string]$RepoName  = "lzfc-file-converter",
    [string]$Version   = $(if ($env:LZFC_VERSION) { $env:LZFC_VERSION } else { "latest" }),
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "LZFC"),
    [switch]$NoPath,
    [switch]$ClassicOnly
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

function Test-WindowsCompatibility {
    if ($env:OS -ne "Windows_NT") {
        throw "LZFC only supports Windows."
    }
    $os = [Environment]::OSVersion.Version
    if ($os.Major -lt 10 -or $os.Build -lt 19041) {
        throw "LZFC requires Windows 10 (build 19041+) or Windows 11. Detected build $($os.Build)."
    }
    if ($os.Build -lt 22000) {
        Write-Warning "Windows build $($os.Build) detected. The native modern context menu requires Windows 11 (22000+); classic context menu integration will be used."
    }
}

function Get-TargetArch {
    $raw = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    switch ($raw.ToUpperInvariant()) {
        "AMD64" { return "amd64" }
        "ARM64" { return "arm64" }
        default { throw "Unsupported Windows architecture '$raw'. LZFC provides builds for amd64 and arm64." }
    }
}

function Get-ReleaseAssetUrls {
    param([string]$Owner, [string]$Repo, [string]$Tag, [string]$Arch)

    $apiUrl = if ($Tag -eq "latest") {
        "https://api.github.com/repos/$Owner/$Repo/releases/latest"
    } else {
        "https://api.github.com/repos/$Owner/$Repo/releases/tags/$Tag"
    }

    $headers = @{ "User-Agent" = "lzfc-installer" }
    try {
        $release = Invoke-RestMethod -Uri $apiUrl -Headers $headers -UseBasicParsing
    } catch {
        throw "Failed to query GitHub release metadata from '$apiUrl'. Set `$env:LZFC_REPO_OWNER if installing from a fork. Error: $($_.Exception.Message)"
    }

    $zipName = "lzfc-windows-$Arch.zip"
    $zipAsset = $release.assets | Where-Object { $_.name -eq $zipName } | Select-Object -First 1
    $sumAsset = $release.assets | Where-Object { $_.name -eq "SHA256SUMS.txt" } | Select-Object -First 1

    if (-not $zipAsset) { throw "Release $($release.tag_name) does not contain asset '$zipName'." }
    if (-not $sumAsset) { throw "Release $($release.tag_name) does not contain 'SHA256SUMS.txt'. Refusing unverified installation." }

    return @{
        Tag     = $release.tag_name
        ZipName = $zipName
        ZipUrl  = $zipAsset.browser_download_url
        SumUrl  = $sumAsset.browser_download_url
    }
}

function Assert-Sha256Match {
    param([string]$FilePath, [string]$FileName, [string]$SumsPath)

    $expected = $null
    foreach ($line in Get-Content -Path $SumsPath) {
        if ($line -match '^\s*([0-9a-fA-F]{64})\s+\*?(.+?)\s*$') {
            if ($Matches[2] -eq $FileName) {
                $expected = $Matches[1].ToLowerInvariant()
                break
            }
        }
    }
    if (-not $expected) {
        throw "Checksum entry for '$FileName' not found in SHA256SUMS.txt. Aborting."
    }

    $actual = (Get-FileHash -Path $FilePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) {
        throw "SHA256 verification failed for '$FileName'. Expected $expected, got $actual."
    }
}

function Add-UserPath {
    param([string]$Dir)
    $current = [Environment]::GetEnvironmentVariable("Path", "User")
    $parts = @()
    if ($current) {
        $parts = $current -split ";" | Where-Object { $_ -ne "" }
    }
    if ($parts -notcontains $Dir) {
        $updated = ($parts + $Dir) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $updated, "User")
        $env:Path = "$env:Path;$Dir"
    }
}

function Test-DeveloperMode {
    $reg = Get-ItemProperty -Path "HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock" -ErrorAction SilentlyContinue
    return ($null -ne $reg -and $reg.AllowDevelopmentWithoutDevLicense -eq 1)
}

function Test-CertTrusted {
    param([string]$CerPath)
    if (-not (Test-Path $CerPath)) { return $false }
    $cert = New-Object System.Security.Cryptography.X509Certificates.X509Certificate2($CerPath)
    $thumb = $cert.Thumbprint
    foreach ($store in @("Cert:\LocalMachine\TrustedPeople", "Cert:\LocalMachine\Root")) {
        if (Get-ChildItem -Path $store -ErrorAction SilentlyContinue | Where-Object { $_.Thumbprint -eq $thumb }) {
            return $true
        }
    }
    return $false
}

function Test-IsAdmin {
    $id = [Security.Principal.WindowsIdentity]::GetCurrent()
    $p = New-Object Security.Principal.WindowsPrincipal($id)
    return $p.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Register-ShellIntegration {
    param([string]$Dir, [switch]$ClassicFallbackOnly)

    $manifest = Join-Path $Dir "AppxManifest.xml"
    $msix = Join-Path $Dir "lzfc.msix"
    $cer = Join-Path $Dir "lzfc.cer"
    $exe = Join-Path $Dir "lzfc.exe"
    $os = [Environment]::OSVersion.Version

    if (-not $ClassicFallbackOnly -and $os.Build -ge 22000) {
        # Remove previous sparse package registration if upgrading.
        Get-AppxPackage -Name "LZFC.FileConverter" -ErrorAction SilentlyContinue | Remove-AppxPackage -ErrorAction SilentlyContinue

        if ((Test-DeveloperMode) -and (Test-Path $manifest)) {
            Add-AppxPackage -Register $manifest -ExternalLocation $Dir
            Write-Host "Registered Windows 11 modern context menu via Developer Mode sparse package." -ForegroundColor Green
            return
        }

        if (Test-Path $msix) {
            if ((Test-Path $cer) -and -not (Test-CertTrusted $cer)) {
                if (Test-IsAdmin) {
                    Import-Certificate -FilePath $cer -CertStoreLocation "Cert:\LocalMachine\TrustedPeople" | Out-Null
                } else {
                    Write-Host "Windows 11 requires trusting the release certificate in LocalMachine\TrustedPeople to display the native top-level context menu." -ForegroundColor Yellow
                    try {
                        $escapedCer = $cer.Replace("'", "''")
                        $cmd = "Import-Certificate -FilePath '$escapedCer' -CertStoreLocation 'Cert:\LocalMachine\TrustedPeople' | Out-Null"
                        Start-Process -FilePath "powershell.exe" -ArgumentList "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", $cmd -Verb RunAs -Wait
                    } catch {
                        Write-Warning "Elevation declined or failed. Falling back to per-user classic context menu ('Show more options')."
                    }
                }
            }

            if (-not (Test-Path $cer) -or (Test-CertTrusted $cer)) {
                Add-AppxPackage -Path $msix -ExternalLocation $Dir
                Write-Host "Registered Windows 11 modern context menu via Sparse MSIX package." -ForegroundColor Green
                return
            }
        }
    }

    & $exe register-classic
    if ($LASTEXITCODE -ne 0) {
        throw "Classic shell registration failed with exit code $LASTEXITCODE."
    }
    Write-Host "Registered per-user context menu (accessible via 'Show more options' on Windows 11)." -ForegroundColor Yellow
}

# --- Main ---
Test-WindowsCompatibility
$arch = Get-TargetArch
Write-Host "Installing LZFC ($arch) into $InstallDir ..." -ForegroundColor Cyan

$assets = Get-ReleaseAssetUrls -Owner $RepoOwner -Repo $RepoName -Tag $Version -Arch $arch
$tempDir = Join-Path ([IO.Path]::GetTempPath()) ("lzfc-install-" + [Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tempDir -Force | Out-Null

try {
    $zipPath = Join-Path $tempDir $assets.ZipName
    $sumsPath = Join-Path $tempDir "SHA256SUMS.txt"

    Write-Host "Downloading $($assets.Tag) ($($assets.ZipName))..."
    Invoke-WebRequest -Uri $assets.ZipUrl -OutFile $zipPath -UseBasicParsing
    Invoke-WebRequest -Uri $assets.SumUrl -OutFile $sumsPath -UseBasicParsing

    Write-Host "Verifying SHA256 checksum..."
    Assert-Sha256Match -FilePath $zipPath -FileName $assets.ZipName -SumsPath $sumsPath

    # Unregister existing package before overwriting binaries.
    Get-AppxPackage -Name "LZFC.FileConverter" -ErrorAction SilentlyContinue | Remove-AppxPackage -ErrorAction SilentlyContinue

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Expand-Archive -Path $zipPath -DestinationPath $InstallDir -Force

    if (-not $NoPath) {
        Add-UserPath -Dir $InstallDir
    }

    Register-ShellIntegration -Dir $InstallDir -ClassicFallbackOnly:$ClassicOnly
    Write-Host "LZFC $($assets.Tag) installed successfully." -ForegroundColor Green
} finally {
    Remove-Item -Path $tempDir -Recurse -Force -ErrorAction SilentlyContinue
}
