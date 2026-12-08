param([string]$Compiler = $env:ISCC_PATH)
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    if (!$Compiler) {
        $candidates = @('tools/InnoSetup/ISCC.exe', "${env:ProgramFiles}/Inno Setup 7/ISCC.exe", "${env:ProgramFiles(x86)}/Inno Setup 6/ISCC.exe")
        $Compiler = $candidates | Where-Object { Test-Path $_ } | Select-Object -First 1
    }
    if (!$Compiler) { throw 'Install Inno Setup 6/7 or pass -Compiler <path to ISCC.exe>.' }
    New-Item -ItemType Directory -Force staging, dist | Out-Null
    go test ./...
    if ($LASTEXITCODE) { throw 'Go tests failed' }
    go vet ./...
    if ($LASTEXITCODE) { throw 'Go vet failed' }
    foreach ($script in @('ui/app.js','ui/editor.js')) {
        node --check $script
        if ($LASTEXITCODE) { throw "JavaScript check failed: $script" }
    }
    go build -trimpath -ldflags '-H=windowsgui -s -w' -o staging/Folio.exe .
    if ($LASTEXITCODE) { throw 'Go build failed' }
    & $Compiler packaging/Folio.iss
    if ($LASTEXITCODE) { throw 'Installer compilation failed' }
    $portable = @('staging/Folio.exe','README.txt','MARKED-LICENSE.txt','PRISM-LICENSE.txt','VERSION','CHANGELOG.md','packaging/Sample')
    Compress-Archive -Path $portable -DestinationPath dist/Folio-Windows-x64.zip -Force
    $version = (Get-Content VERSION -Raw).Trim()
    @("dist/Folio-Setup-$version-x64.exe", 'dist/Folio-Windows-x64.zip') | ForEach-Object {
        $file = Get-Item $_
        "$((Get-FileHash $file -Algorithm SHA256).Hash.ToLowerInvariant())  $($file.Name)"
    } | Set-Content dist/SHA256.txt -Encoding ascii
} finally { Pop-Location }
