
$env:GOPATH = 'C:\Users\15056\go'
$env:PATH = 'C:\Users\15056\go\bin;D:\02_Software\go\bin;' + $env:PATH
Set-Location 'D:\01_HJ_Work\00_Person\04_Project\10_Nex-A-Promax'
Start-Process -FilePath ".\build\bin\mockapi.exe" -ArgumentList "--addr",":18101","--reply","mock-reply-ok" -WindowStyle Hidden
Start-Sleep -Seconds 1
$env:NEXA_E2E_BASEURL = 'http://127.0.0.1:18101/v1'
$env:NEXA_CLOUD_ADDR = '127.0.0.1:18099'
$p = Start-Process -FilePath ".\build\bin\nex-a-promax.exe" -PassThru -WindowStyle Minimized
Start-Sleep -Seconds 6
try {
  $h = Invoke-WebRequest -Uri 'http://127.0.0.1:18099/api/health' -TimeoutSec 5 -UseBasicParsing
  Write-Host ("HEALTH " + $h.StatusCode + " " + $h.Content)
} catch { Write-Host ("HEALTH FAIL " + $_.Exception.Message) }
try {
  $t = Invoke-WebRequest -Uri 'http://127.0.0.1:18099/api/turn' -Method Post -Body '{"tabId":"e2e-tab2","text":"hello mock"}' -ContentType 'application/json' -TimeoutSec 30 -UseBasicParsing
  Write-Host ("TURN " + $t.StatusCode + " " + $t.Content + " err=" + $t.Headers['X-NexA-Error'])
} catch { Write-Host ("TURN FAIL " + $_.Exception.Message) }
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
Get-Process mockapi -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1
Get-ChildItem (Join-Path $env:USERPROFILE '.nex-a-promax\sessions') | ForEach-Object { $_.Name + ' ' + $_.Length + 'B' }
