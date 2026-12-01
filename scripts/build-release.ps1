<#
.SYNOPSIS
    Builds release artifacts for LZFC (Go binary, C++ COM DLL, Sparse MSIX, Zip, and SHA256SUMS.txt).
#>
[CmdletBinding()]
param(
    [string]$Version = "0.1.0",
    [ValidateSet("amd64", "arm64")]
    [string]$Arch = "amd64",
    [string]$OutDir = "dist",
    [string]$CertPfx = "",
    [string]$CertPassword = ""
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$outRoot = Join-Path $repoRoot $OutDir
$stageDir = Join-Path $outRoot "stage-$Arch"
$msixStage = Join-Path $outRoot "msix-$Arch"
$buildCpp = Join-Path $outRoot "cpp-$Arch"

New-Item -ItemType Directory -Path $outRoot, $stageDir, $msixStage, $buildCpp -Force | Out-Null

# 1. Build Go binary.
Write-Host "Building lzfc.exe ($Arch, version $Version)..." -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = $Arch
& go build -trimpath -ldflags "-s -w -X main.version=$Version" -o (Join-Path $stageDir "lzfc.exe") (Join-Path $repoRoot "cmd\lzfc")
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

# 2. Build native C++ COM DLL (lzfc_shell.dll).
Write-Host "Building lzfc_shell.dll ($Arch)..." -ForegroundColor Cyan
$cmakeArch = if ($Arch -eq "arm64") { "ARM64" } else { "x64" }
$nativeSrc = Join-Path $repoRoot "internal\shell\native"
$cmakeCmd = Get-Command "cmake.exe" -ErrorAction SilentlyContinue
if ($cmakeCmd) {
    & $cmakeCmd.Source -S $nativeSrc -B $buildCpp -A $cmakeArch
    if ($LASTEXITCODE -ne 0) { throw "cmake configure failed" }
    & $cmakeCmd.Source --build $buildCpp --config Release
    if ($LASTEXITCODE -ne 0) { throw "cmake build failed" }

    $dllPath = Join-Path $buildCpp "Release\lzfc_shell.dll"
    if (-not (Test-Path $dllPath)) { throw "Built DLL not found at $dllPath" }
    Copy-Item $dllPath (Join-Path $stageDir "lzfc_shell.dll") -Force
} elseif ($Arch -eq "amd64") {
    $gpp = Get-Command "g++.exe" -ErrorAction SilentlyContinue
    if (-not $gpp) {
        $gpp = Get-ChildItem "$env:LOCALAPPDATA\Microsoft\WinGet\Packages" -Filter "g++.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1
    }
    if (-not $gpp) { throw "Neither cmake.exe nor g++.exe was found." }
    $gppPath = if ($gpp.FullName) { $gpp.FullName } else { $gpp.Source }
    $env:Path = "$(Split-Path $gppPath);$env:Path"
    & $gppPath -std=c++17 -O2 -shared -static -DUNICODE -D_UNICODE -DWIN32_LEAN_AND_MEAN -DNOMINMAX `
        (Join-Path $nativeSrc "dllmain.cpp") (Join-Path $nativeSrc "ExplorerCommand.cpp") (Join-Path $nativeSrc "lzfc_shell.def") `
        -o (Join-Path $stageDir "lzfc_shell.dll") -lole32 -lshlwapi -lshell32 -luuid
    if ($LASTEXITCODE -ne 0) { throw "g++ build failed" }
} else {
    throw "cmake.exe with Visual Studio ARM64 tools is required to build arm64 lzfc_shell.dll."
}

# 3. Stage Sparse MSIX manifest and assets.
$sparseSrc = Join-Path $repoRoot "internal\shell\sparse"
Copy-Item (Join-Path $sparseSrc "lzfc.ico") (Join-Path $stageDir "lzfc.ico") -Force
Copy-Item (Join-Path $sparseSrc "Assets") (Join-Path $stageDir "Assets") -Recurse -Force
Copy-Item (Join-Path $sparseSrc "Assets") (Join-Path $msixStage "Assets") -Recurse -Force

$msixVer = if ($Version -match '^\d+\.\d+\.\d+$') { "$Version.0" } else { "1.0.0.0" }
$manifestXml = Get-Content (Join-Path $sparseSrc "AppxManifest.xml") -Raw
$manifestXml = $manifestXml.Replace('ProcessorArchitecture="x64"', "ProcessorArchitecture=`"$cmakeArch`"")
$manifestXml = $manifestXml.Replace('Version="1.0.0.0"', "Version=`"$msixVer`"")
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
[System.IO.File]::WriteAllText((Join-Path $stageDir "AppxManifest.xml"), $manifestXml, $utf8NoBom)
[System.IO.File]::WriteAllText((Join-Path $msixStage "AppxManifest.xml"), $manifestXml, $utf8NoBom)

# 4. Pack and sign Sparse MSIX if Windows SDK tools are available.
$makeAppx = Get-Command "makeappx.exe" -ErrorAction SilentlyContinue
if (-not $makeAppx) {
    $kitRoot = "C:\Program Files (x86)\Windows Kits\10\bin"
    if (Test-Path $kitRoot) {
        $makeAppx = Get-ChildItem -Path $kitRoot -Filter "makeappx.exe" -Recurse -ErrorAction SilentlyContinue |
            Where-Object { $_.FullName -like "*\x64\*" } | Sort-Object FullName -Descending | Select-Object -First 1
    }
}

if ($makeAppx) {
    $makeAppxPath = if ($makeAppx.FullName) { $makeAppx.FullName } else { $makeAppx.Source }
    $signToolPath = Join-Path (Split-Path $makeAppxPath) "signtool.exe"
    $msixOut = Join-Path $stageDir "lzfc.msix"
    & $makeAppxPath pack /d $msixStage /p $msixOut /o
    if ($LASTEXITCODE -ne 0) { throw "makeappx pack failed" }

    if ($CertPfx -and (Test-Path $CertPfx)) {
        $signArgs = @("sign", "/fd", "SHA256", "/f", $CertPfx)
        if ($CertPassword) { $signArgs += @("/p", $CertPassword) }
        $signArgs += $msixOut
        & $signToolPath @signArgs
        if ($LASTEXITCODE -ne 0) { throw "signtool failed" }
    } elseif (Test-Path $signToolPath) {
        Write-Host "Creating self-signed certificate (CN=LZFC) for Sparse MSIX..." -ForegroundColor Yellow
        $cert = New-SelfSignedCertificate -Type Custom -Subject "CN=LZFC" -KeyUsage DigitalSignature -FriendlyName "LZFC Release Signing" -CertStoreLocation "Cert:\CurrentUser\My" -TextExtension @("2.5.29.37={text}1.3.6.1.5.5.7.3.3", "2.5.29.19={text}")
        $tmpPfx = Join-Path $outRoot "lzfc-signing-$Arch.pfx"
        $tmpCer = Join-Path $stageDir "lzfc.cer"
        $secPwd = ConvertTo-SecureString -String "lzfc-temp-pass" -Force -AsPlainText
        Export-PfxCertificate -Cert $cert -FilePath $tmpPfx -Password $secPwd | Out-Null
        Export-Certificate -Cert $cert -FilePath $tmpCer | Out-Null
        & $signToolPath sign /fd SHA256 /f $tmpPfx /p "lzfc-temp-pass" $msixOut
        if ($LASTEXITCODE -ne 0) { throw "signtool self-sign failed" }
        Remove-Item $tmpPfx -Force -ErrorAction SilentlyContinue
        Remove-Item "Cert:\CurrentUser\My\$($cert.Thumbprint)" -ErrorAction SilentlyContinue
    }
} else {
    Write-Warning "makeappx.exe not found; skipping lzfc.msix creation (Developer Mode manifest registration still included)."
}

# 5. Create zip archive and update SHA256SUMS.txt.
$zipName = "lzfc-windows-$Arch.zip"
$zipPath = Join-Path $outRoot $zipName
if (Test-Path $zipPath) { Remove-Item $zipPath -Force }
Compress-Archive -Path (Join-Path $stageDir "*") -DestinationPath $zipPath -CompressionLevel Optimal

$hash = (Get-FileHash -Path $zipPath -Algorithm SHA256).Hash.ToLowerInvariant()
$sumsFile = Join-Path $outRoot "SHA256SUMS.txt"
$existing = if (Test-Path $sumsFile) {
    Get-Content $sumsFile | Where-Object { $_ -notmatch "\s+$zipName$" }
} else { @() }
($existing + "$hash  $zipName") | Set-Content -Path $sumsFile -Encoding Ascii

Write-Host "Built $zipPath (SHA256: $hash)" -ForegroundColor Green
