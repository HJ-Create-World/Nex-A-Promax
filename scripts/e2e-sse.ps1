
$env:PATH = 'C:\Users\15056\go\bin;D:\02_Software\go\bin;' + $env:PATH
Set-Location 'D:\01_HJ_Work\00_Person\04_Project\10_Nex-A-Promax'
Start-Process -FilePath ".\build\bin\mockapi.exe" -ArgumentList "--addr",":18101","--reply","sse-check-ok" -WindowStyle Hidden
Start-Sleep -Seconds 1
$env:NEXA_E2E_BASEURL = 'http://127.0.0.1:18101/v1'
$env:NEXA_CLOUD_ADDR = '127.0.0.1:18099'
$p = Start-Process -FilePath ".\build\bin\nex-a-promax.exe" -PassThru -WindowStyle Minimized
Start-Sleep -Seconds 6
# 先订阅 SSE 收 5 秒帧
$job = Start-Job -ScriptBlock {
  $req = [System.Net.HttpWebRequest]::Create('http://127.0.0.1:18099/api/events?tab=e2e-sse')
  $req.Timeout = 15000; $req.ReadWriteTimeout = 15000
  $resp = $req.GetResponse()
  $reader = New-Object System.IO.StreamReader($resp.GetResponseStream())
  $sw = [Diagnostics.Stopwatch]::StartNew()
  while ($sw.Elapsed.TotalSeconds -lt 6) {
    $line = $reader.ReadLine()
    if ($line) { Write-Output $line }
  }
  $resp.Close()
}
Start-Sleep -Milliseconds 800
$t = Invoke-WebRequest -Uri 'http://127.0.0.1:18099/api/turn' -Method Post -Body '{"tabId":"e2e-sse","text":"hello sse"}' -ContentType 'application/json' -TimeoutSec 30 -UseBasicParsing
Write-Host ("TURN " + $t.StatusCode)
Wait-Job $job -Timeout 20 | Out-Null
Receive-Job $job
Remove-Job $job -Force
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
Get-Process mockapi -ErrorAction SilentlyContinue | Stop-Process -Force
