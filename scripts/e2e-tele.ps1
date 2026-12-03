$env:GOPATH = 'C:\Users\15056\go'
$env:PATH = 'C:\Users\15056\go\bin;D:\02_Software\go\bin;' + $env:PATH
Set-Location 'D:\01_HJ_Work\00_Person\04_Project\10_Nex-A-Promax'
Start-Process -FilePath ".\build\bin\mockapi.exe" -ArgumentList "--addr",":18101","--reply","mock-reply-ok" -WindowStyle Hidden
Start-Sleep -Seconds 1
$env:NEXA_E2E_BASEURL = 'http://127.0.0.1:18101/v1'
$env:NEXA_CLOUD_ADDR = '127.0.0.1:18099'
$env:NEXA_TELEMETRY = '1'
$dataDir = Join-Path $env:USERPROFILE '.nex-a-promax'
Remove-Item (Join-Path $dataDir 'telemetry.json') -ErrorAction SilentlyContinue
$p = Start-Process -FilePath ".\build\bin\nex-a-promax.exe" -PassThru -WindowStyle Minimized
Start-Sleep -Seconds 6
try {
  $t = Invoke-WebRequest -Uri 'http://127.0.0.1:18099/api/turn' -Method Post -Body '{"tabId":"tele-tab","text":"hello mock"}' -ContentType 'application/json' -TimeoutSec 30 -UseBasicParsing
  Write-Host ("TURN " + $t.StatusCode)
} catch { Write-Host ("TURN FAIL " + $_.Exception.Message) }
Start-Sleep -Seconds 1
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
Get-Process mockapi -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1
$tp = Join-Path $dataDir 'telemetry.json'
if (Test-Path $tp) { Get-Content $tp -Raw } else { Write-Host "NO TELEMETRY FILE" }
$sj = Get-ChildItem (Join-Path $dataDir 'sessions') -Filter 'session_tele-tab*' -ErrorAction SilentlyContinue
if ($sj) { $raw = Get-Content $sj[0].FullName -Raw; Write-Host ("SESSION has-reply=" + ($raw -match 'mock-reply-ok') + " lines=" + ($raw -split "`n").Count) } else { Write-Host "NO SESSION FILE" }