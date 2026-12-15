param(
    [switch]$Docker,
    [switch]$NoBrowser,
    [switch]$Desktop,
    [string]$MySQLHome = 'C:\Program Files\MySQL\MySQL Server 8.0'
)

$ErrorActionPreference = 'Stop'
$projectDir = Split-Path $PSScriptRoot -Parent
Push-Location $projectDir
try {
    $envFile = Join-Path $projectDir '.env.lab'
    if (-not (Test-Path -LiteralPath $envFile)) {
        function New-LabSecret {
            $bytes = New-Object byte[] 24
            $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
            try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
            return ([BitConverter]::ToString($bytes)).Replace('-', '').ToLowerInvariant()
        }
        $settings = @(
            'LAB_MYSQL_ROOT_PASSWORD=' + (New-LabSecret)
            'DB_PASSWORD=' + (New-LabSecret)
            'SESSION_KEY=' + (New-LabSecret)
            'LAB_ADMIN_PASSWORD=' + (New-LabSecret)
            'LAB_USER_PASSWORD=' + (New-LabSecret)
            'LAB_HTTP_PORT=8025'
            'LAB_DB_PORT=3308'
        )
        [IO.File]::WriteAllLines($envFile, $settings, (New-Object Text.UTF8Encoding($false)))
        Write-Host 'Created .env.lab with random local passwords.'
    }

    foreach ($line in Get-Content -LiteralPath $envFile -Encoding UTF8) {
        if ($line -match '^(LAB_MYSQL_ROOT_PASSWORD|DB_PASSWORD|SESSION_KEY|LAB_ADMIN_PASSWORD|LAB_USER_PASSWORD|LAB_HTTP_PORT|LAB_DB_PORT)=(.*)$') {
            [Environment]::SetEnvironmentVariable($Matches[1], $Matches[2], 'Process')
        }
    }
    foreach ($key in @('LAB_MYSQL_ROOT_PASSWORD','DB_PASSWORD','SESSION_KEY','LAB_ADMIN_PASSWORD','LAB_USER_PASSWORD')) {
        if (-not [Environment]::GetEnvironmentVariable($key, 'Process')) { throw "Set $key in .env.lab." }
    }
    $dbPort = [int]$env:LAB_DB_PORT
    $httpPort = [int]$env:LAB_HTTP_PORT

    if ($Docker) {
        docker compose --env-file .env.lab -f docker-compose.lab.yml up -d --wait db
        if ($LASTEXITCODE -ne 0) { throw 'Start Docker Desktop, then repeat this command.' }
        docker compose --env-file .env.lab -f docker-compose.lab.yml build app seed
        if ($LASTEXITCODE -ne 0) { throw 'Docker build failed.' }
        docker compose --env-file .env.lab -f docker-compose.lab.yml run --rm seed
        if ($LASTEXITCODE -ne 0) { throw 'Demo data initialization failed.' }
        docker compose --env-file .env.lab -f docker-compose.lab.yml up -d app
        if ($LASTEXITCODE -ne 0) { throw 'Application startup failed.' }
    } else {
        $mysqld = Join-Path $MySQLHome 'bin\mysqld.exe'
        $mysql = Join-Path $MySQLHome 'bin\mysql.exe'
        if (-not (Test-Path -LiteralPath $mysqld)) { throw "MySQL server not found at $MySQLHome. Use -MySQLHome or -Docker." }
        $cacheDir = Join-Path $projectDir '.cache'
        $dataDir = Join-Path $cacheDir 'mysql-data'
        $binDir = Join-Path $cacheDir 'bin'
        New-Item -ItemType Directory -Force -Path $dataDir,$binDir,"$cacheDir\go-build","$cacheDir\go-tmp","$cacheDir\uploads" | Out-Null
        $env:GOCACHE = Join-Path $cacheDir 'go-build'
        $env:GOTMPDIR = Join-Path $cacheDir 'go-tmp'
        $fresh = -not (Test-Path -LiteralPath (Join-Path $dataDir 'mysql'))
        if ($fresh) {
            & $mysqld --no-defaults --initialize-insecure "--basedir=$MySQLHome" "--datadir=$dataDir"
            if ($LASTEXITCODE -ne 0) { throw 'Could not initialize the separate lab MySQL instance.' }
        }
        $mysqlPidFile = Join-Path $cacheDir 'mysql.pid'
        $mysqlProcess = $null
        if (Test-Path -LiteralPath $mysqlPidFile) {
            $mysqlProcess = Get-Process -Id ([int](Get-Content -LiteralPath $mysqlPidFile)) -ErrorAction SilentlyContinue
        }
        if (-not $mysqlProcess) {
            $mysqlArgs = @('--no-defaults', "--basedir=`"$MySQLHome`"", "--datadir=`"$dataDir`"", "--port=$dbPort", '--bind-address=127.0.0.1', '--mysqlx=OFF', "--pid-file=`"$mysqlPidFile`"", "--log-error=`"$cacheDir\mysql.log`"")
            $mysqlProcess = Start-Process -FilePath $mysqld -ArgumentList $mysqlArgs -WindowStyle Hidden -PassThru
        }
        $clientFile = Join-Path $cacheDir 'mysql-client.cnf'
        function Write-ClientConfig([string]$Password) {
            $escaped = $Password.Replace('\', '\\').Replace('"', '\"')
            $config = @('[client]', 'user=root', "password=`"$escaped`"", 'host=127.0.0.1', "port=$dbPort", 'protocol=tcp')
            [IO.File]::WriteAllLines($clientFile, $config, (New-Object Text.UTF8Encoding($false)))
        }
        $bootstrap = $fresh -or -not (Test-Path -LiteralPath (Join-Path $cacheDir 'mysql-configured'))
        if ($bootstrap) { Write-ClientConfig '' } else { Write-ClientConfig $env:LAB_MYSQL_ROOT_PASSWORD }
        $actualDir = ''
        for ($attempt = 0; $attempt -lt 60; $attempt++) {
            $previousErrorAction = $ErrorActionPreference
            $ErrorActionPreference = 'Continue'
            try {
                $actualDir = & $mysql "--defaults-file=$clientFile" --batch --raw --skip-column-names --execute='SELECT @@datadir' 2>$null
            } finally { $ErrorActionPreference = $previousErrorAction }
            if ($LASTEXITCODE -eq 0) { break }
            if ($mysqlProcess.HasExited) { throw "Lab MySQL exited. See $cacheDir\mysql.log." }
            Start-Sleep -Seconds 1
        }
        # Verify the server before any writes, even if another MySQL uses the chosen port.
        if (-not $actualDir -or [IO.Path]::GetFullPath($actualDir.Trim()).TrimEnd('\','/') -ne [IO.Path]::GetFullPath($dataDir).TrimEnd('\','/')) {
            throw 'The selected MySQL port does not belong to this lab data directory. No SQL initialization was performed.'
        }
        function Quote-Sql([string]$Value) { return "'" + $Value.Replace('\', '\\').Replace("'", "''") + "'" }
        if ($bootstrap) {
            $setupSql = "CREATE DATABASE IF NOT EXISTS messanger_lab4_part2 CHARACTER SET utf8mb4; CREATE USER 'messenger_lab'@'127.0.0.1' IDENTIFIED BY $(Quote-Sql $env:DB_PASSWORD); GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, REFERENCES, INDEX ON messanger_lab4_part2.* TO 'messenger_lab'@'127.0.0.1'; ALTER USER 'root'@'localhost' IDENTIFIED BY $(Quote-Sql $env:LAB_MYSQL_ROOT_PASSWORD);"
            $setupSql | & $mysql "--defaults-file=$clientFile"
            if ($LASTEXITCODE -ne 0) { throw 'Lab database setup failed.' }
            New-Item -ItemType File -Path (Join-Path $cacheDir 'mysql-configured') -Force | Out-Null
            Write-ClientConfig $env:LAB_MYSQL_ROOT_PASSWORD
        }
        $env:DB_HOST = '127.0.0.1'
        $env:DB_PORT = [string]$dbPort
        $env:DB_NAME = 'messanger_lab4_part2'
        $env:DB_USER = 'messenger_lab'
        $env:HTTP_ADDR = "127.0.0.1:$httpPort"
        $env:UPLOAD_DIR = Join-Path $cacheDir 'uploads'
        go run -mod=readonly ./cmd/seed -init
        if ($LASTEXITCODE -ne 0) { throw 'Lab schema/demo initialization failed.' }
        $serverExe = Join-Path $binDir 'messenger-lab.exe'
        $appPidFile = Join-Path $cacheDir 'app.pid'
        if (Test-Path -LiteralPath $appPidFile) {
            $appProcess = Get-Process -Id ([int](Get-Content -LiteralPath $appPidFile)) -ErrorAction SilentlyContinue
            if ($appProcess -and $appProcess.Path -eq $serverExe) {
                Stop-Process -Id $appProcess.Id
                Wait-Process -Id $appProcess.Id -Timeout 10 -ErrorAction SilentlyContinue
            }
        }
        go build -mod=readonly -o $serverExe ./cmd/server
        if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
        $appProcess = Start-Process -FilePath $serverExe -WorkingDirectory $projectDir -WindowStyle Hidden -PassThru -RedirectStandardOutput "$cacheDir\app.log" -RedirectStandardError "$cacheDir\app-error.log"
        Set-Content -LiteralPath $appPidFile -Value $appProcess.Id
    }
    $loginUrl = "http://127.0.0.1:$httpPort/login"
    $ready = $false
    for ($attempt = 0; $attempt -lt 30; $attempt++) {
        try {
            $response = Invoke-WebRequest -Uri $loginUrl -UseBasicParsing -TimeoutSec 2
            if ($response.StatusCode -eq 200) { $ready = $true; break }
        } catch { Start-Sleep -Seconds 1 }
    }
    if (-not $ready) { throw 'The application did not become ready. Check .cache/app-error.log or Docker logs.' }
    Write-Host "Lab is ready: $loginUrl"
    Write-Host 'Accounts: admin@example.test, alex@example.test, boris@example.test, vera@example.test'
    Write-Host 'Passwords: LAB_ADMIN_PASSWORD and LAB_USER_PASSWORD in .env.lab.'
    if ($Desktop) {
        $env:MESSENGER_URL = $loginUrl
        $env:MESSENGER_USER_DATA = Join-Path $projectDir '.cache\desktop-profile'
        $env:ELECTRON_RUN_AS_NODE = $null
        New-Item -ItemType Directory -Path $env:MESSENGER_USER_DATA -Force | Out-Null
        $desktopExe = Join-Path $projectDir 'desktop\dist\win-unpacked\Messenger Lab.exe'
        if (Test-Path -LiteralPath $desktopExe) {
            Start-Process -FilePath $desktopExe -WorkingDirectory $projectDir
        } else {
            $electronExe = Join-Path $projectDir 'desktop\node_modules\electron\dist\electron.exe'
            if (-not (Test-Path -LiteralPath $electronExe)) { throw 'Build the desktop app first: cd desktop; npm ci; npm run dist.' }
            Start-Process -FilePath $electronExe -ArgumentList ('"' + (Join-Path $projectDir 'desktop') + '"') -WorkingDirectory $projectDir
        }
    } elseif (-not $NoBrowser) { Start-Process $loginUrl }
} finally {
    Pop-Location
}
