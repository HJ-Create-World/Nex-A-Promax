# release.ps1 - OTA 发布一条龙：build -> sha256 -> sign manifest -> upload GitHub Release
# 用法: powershell -File scripts\release.ps1 -Version 0.1.1 [-DryRun]
# 前置: gh auth 登录; build\ota-drill\release.sk 私钥存在（或 -Sk 指定路径）
param(
  [Parameter(Mandatory=$true)][string]$Version,
  [string]$Sk = 'build\ota-drill\release.sk',
  [switch]$DryRun
)
$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot | Split-Path
Set-Location $root

Write-Host '== [1/6] wails build ==' -ForegroundColor Cyan
$env:GOPATH='C:\Users\15056\go'; $env:GOMODCACHE='C:\Users\15056\go\pkg\mod'; $env:GOCACHE='C:\Users\15056\AppData\Local\go-build'
$env:PATH='C:\Users\15056\go\bin;D:\02_Software\go\bin;' + $env:PATH
wails build
if ($LASTEXITCODE -ne 0) { throw 'build failed' }
$exe = 'build\bin\nex-a-promax.exe'

Write-Host '== [2/6] stage release dir ==' -ForegroundColor Cyan
$stage = 'build\release'
if (Test-Path $stage) { Remove-Item $stage -Recurse -Force }
New-Item $stage -ItemType Directory | Out-Null
Copy-Item $exe "$stage\nex-a-promax-$Version.exe"

Write-Host '== [3/6] sha256 ==' -ForegroundColor Cyan
$sha = (Get-FileHash "$stage\nex-a-promax-$Version.exe" -Algorithm SHA256).Hash.ToLower()
Write-Host "sha256=$sha"

Write-Host '== [4/6] manifest + sign ==' -ForegroundColor Cyan
$manifest = @{ version = $Version; url = "https://github.com/HJ-Create-World/Nex-A-Promax/releases/download/v$Version/nex-a-promax-$Version.exe"; sha256 = $sha; notes = "Nex-A-Promax v$Version" } | ConvertTo-Json
# 签名必须对『无 signature 字段』的原始 JSON——先落 unsigned，再 otatool sign，再合并
Set-Content "$stage\manifest.json" -Value $manifest -Encoding utf8
go run ./cmd/otatool sign $Sk "$stage\manifest.json"
if ($LASTEXITCODE -ne 0) { throw 'sign failed' }
$sig = (Get-Content "$stage\manifest.json.minisig" | Where-Object { $_ -notlike 'untrusted comment*' }) -join ''
$m = Get-Content "$stage\manifest.json" -Raw | ConvertFrom-Json | ConvertTo-Json -Depth 4
# 把 signature 塞进 manifest（重新序列化不影响验签——验签针对 unsigned 文件）
$unsigned = "$stage\manifest-unsigned.json"
Move-Item "$stage\manifest.json" $unsigned -Force
$obj = Get-Content $unsigned -Raw | ConvertFrom-Json
$obj | Add-Member -NotePropertyName signature -NotePropertyValue $sig
$obj | ConvertTo-Json | Set-Content "$stage\manifest.json" -Encoding utf8

Write-Host '== [5/6] verify (client-side gate) ==' -ForegroundColor Cyan
go run ./cmd/otatool verify build\ota-drill\release.pk $unsigned "$stage\manifest.json.minisig"
if ($LASTEXITCODE -ne 0) { throw 'verify failed' }

Write-Host '== [6/6] upload ==' -ForegroundColor Cyan
if ($DryRun) {
  Write-Host 'DRY RUN - artifacts staged:'
  Get-ChildItem $stage | Format-Table Name, Length -AutoSize | Out-String
  Write-Host "manifest content:"; Get-Content "$stage\manifest.json"
  exit 0
}
$notes = Get-Content "$stage\manifest.json" -Raw
gh release create "v$Version" --repo HJ-Create-World/Nex-A-Promax --title "v$Version" --notes 'OTA release: see manifest.json' "$stage\nex-a-promax-$Version.exe" "$stage\manifest.json" "$stage\manifest.json.minisig"
if ($LASTEXITCODE -ne 0) { throw 'release create failed' }
Write-Host "release v$Version uploaded" -ForegroundColor Green