# e2e-approval.ps1 - 审批流 E2E：deny 规则拦截 shell 工具调用
# 前置: build\bin\{nex-a-promax.exe,mockapi.exe} 已构建
$ErrorActionPreference = 'Continue'
$env:GOPATH = 'C:\Users\15056\go'
$env:PATH = 'C:\Users\15056\go\bin;D:\02_Software\go\bin;' + $env:PATH
Set-Location 'D:\01_HJ_Work\00_Person\04_Project\10_Nex-A-Promax'

# 1. 预置 hooks.json：tool.before + scope tool + match shell → deny
$dataDir = Join-Path $env:USERPROFILE '.nex-a-promax'
$hooks = @{ rules = @(@{ name = 'e2e-deny-shell'; hookPoint = 'tool.before'; scope = 'tool'; match = 'shell'; verdict = 'deny'; reason = 'e2e deny rule' }) }
$hooks | ConvertTo-Json -Depth 5 | Set-Content (Join-Path $dataDir 'hooks.json') -Encoding utf8
Write-Host 'hooks.json seeded (deny shell)'

# 2. mockapi 工具模式（第一轮回 tool_calls shell echo）
Start-Process -FilePath '.\build\bin\mockapi.exe' -ArgumentList '--addr',':18101','--tool' -WindowStyle Hidden
Start-Sleep -Seconds 1
$env:NEXA_E2E_BASEURL = 'http://127.0.0.1:18101/v1'
$env:NEXA_CLOUD_ADDR = '127.0.0.1:18099'
$p = Start-Process -FilePath '.\build\bin\nex-a-promax.exe' -PassThru -WindowStyle Minimized
Start-Sleep -Seconds 6
try {
  $t = Invoke-WebRequest -Uri 'http://127.0.0.1:18099/api/turn' -Method Post -Body '{"tabId":"e2e-appr","text":"run the shell tool"}' -ContentType 'application/json' -TimeoutSec 40 -UseBasicParsing
  Write-Host ('TURN ' + $t.StatusCode + ' body=' + $t.Content)
} catch {
  $resp = $_.Exception.Response
  if ($resp) {
    $sr = New-Object System.IO.StreamReader($resp.GetResponseStream())
    $body = $sr.ReadToEnd()
    Write-Host ('TURN HTTP ' + [int]$resp.StatusCode + ' body=' + $body)
  } else { Write-Host ('TURN FAIL ' + $_.Exception.Message) }
}
# 3. 验证会话文件里有 deny 痕迹（tool_result error / denied）
$sess = Get-ChildItem (Join-Path $dataDir 'sessions') -Filter '*e2e-appr*' -ErrorAction SilentlyContinue
foreach ($f in $sess) {
  $txt = Get-Content $f.FullName -Raw
  $hit = if ($txt -match 'e2e deny rule|denied|approval') { 'DENY-TRACE FOUND' } else { 'NO-DENY-TRACE' }
  Write-Host ($f.Name + ' ' + $f.Length + 'B ' + $hit)
}
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
Get-Process mockapi -ErrorAction SilentlyContinue | Stop-Process -Force
Write-Host 'done'