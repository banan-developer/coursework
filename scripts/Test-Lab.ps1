param([string]$MySQLHome = 'C:\Program Files\MySQL\MySQL Server 8.0')

$ErrorActionPreference = 'Stop'
$projectDir = Split-Path $PSScriptRoot -Parent
Push-Location $projectDir
try {
    $clientFile = Join-Path $projectDir '.cache\mysql-client.cnf'
    $mysql = Join-Path $MySQLHome 'bin\mysql.exe'
    if (-not (Test-Path -LiteralPath $clientFile)) { throw 'Run scripts/Start-Lab.ps1 first.' }
    $actualDir = & $mysql "--defaults-file=$clientFile" --batch --raw --skip-column-names --execute='SELECT @@datadir'
    $expectedDir = Join-Path $projectDir '.cache\mysql-data'
    if ($LASTEXITCODE -ne 0 -or [IO.Path]::GetFullPath($actualDir.Trim()).TrimEnd('\','/') -ne $expectedDir) {
        throw 'Tests require the separate local lab MySQL instance.'
    }
    $testDbName = 'messanger_lab5_test_' + ([Guid]::NewGuid().ToString('N').Substring(0,12))
    & $mysql "--defaults-file=$clientFile" --execute="CREATE DATABASE $testDbName CHARACTER SET utf8mb4; GRANT ALL ON $testDbName.* TO 'messenger_lab'@'127.0.0.1';"
    if ($LASTEXITCODE -ne 0) { throw 'Could not create the empty test database.' }
    foreach ($line in Get-Content -LiteralPath '.env.lab' -Encoding UTF8) {
        if ($line -match '^DB_PASSWORD=(.*)$') { $env:DB_PASSWORD = $Matches[1] }
        if ($line -match '^LAB_DB_PORT=(.*)$') { $env:DB_PORT = $Matches[1] }
    }
    $env:DB_HOST = '127.0.0.1'
    $env:DB_USER = 'messenger_lab'
    $env:LAB_TEST_DB_NAME = $testDbName
    $env:GOCACHE = Join-Path $projectDir '.cache\go-build'
    $env:GOTMPDIR = Join-Path $projectDir '.cache\go-tmp'
    go test -count=1 -mod=readonly ./...
    if ($LASTEXITCODE -ne 0) { throw "Tests failed. Test data remain in $testDbName for inspection." }
    Write-Host "Tests passed. Separate test database: $testDbName"
} finally {
    Pop-Location
}
