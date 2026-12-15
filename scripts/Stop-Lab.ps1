param(
    [switch]$Docker,
    [string]$MySQLHome = 'C:\Program Files\MySQL\MySQL Server 8.0'
)

$ErrorActionPreference = 'Stop'
$projectDir = Split-Path $PSScriptRoot -Parent
Push-Location $projectDir
try {
    if ($Docker) {
        docker compose --env-file .env.lab -f docker-compose.lab.yml stop
        if ($LASTEXITCODE -ne 0) { throw 'Could not stop the lab containers.' }
    } else {
        $pidFile = Join-Path $projectDir '.cache\app.pid'
        if (Test-Path -LiteralPath $pidFile) {
            $appProcess = Get-Process -Id ([int](Get-Content -LiteralPath $pidFile)) -ErrorAction SilentlyContinue
            if ($appProcess -and $appProcess.Path -eq (Join-Path $projectDir '.cache\bin\messenger-lab.exe')) {
                Stop-Process -Id $appProcess.Id
                Wait-Process -Id $appProcess.Id -Timeout 10 -ErrorAction SilentlyContinue
            }
        }
        $clientFile = Join-Path $projectDir '.cache\mysql-client.cnf'
        if (Test-Path -LiteralPath $clientFile) {
            $mysqlBin = Join-Path $MySQLHome 'bin'
            $actualDir = & "$mysqlBin\mysql.exe" "--defaults-file=$clientFile" --batch --raw --skip-column-names --execute='SELECT @@datadir'
            if ($LASTEXITCODE -ne 0 -or [IO.Path]::GetFullPath($actualDir.Trim()).TrimEnd('\','/') -ne (Join-Path $projectDir '.cache\mysql-data')) {
                throw 'Refusing to stop a MySQL instance outside this lab directory.'
            }
            $mysqlProcessId = [int](Get-Content -LiteralPath (Join-Path $projectDir '.cache\mysql.pid'))
            & "$mysqlBin\mysqladmin.exe" "--defaults-file=$clientFile" shutdown
            if ($LASTEXITCODE -ne 0) { throw 'Could not stop the lab MySQL instance.' }
            Wait-Process -Id $mysqlProcessId -Timeout 15 -ErrorAction SilentlyContinue
            if (Get-Process -Id $mysqlProcessId -ErrorAction SilentlyContinue) { throw 'Lab MySQL is still shutting down.' }
        }
    }
    Write-Host 'Lab stopped. Database files and uploads were preserved.'
} finally {
    Pop-Location
}
