# Starts the portable PostgreSQL database
$pgData = Join-Path $PSScriptRoot "bin\pgdata"
$pgBinDir = Join-Path $PSScriptRoot "bin\pgsql\bin"
$pgCtl = Join-Path $pgBinDir "pg_ctl.exe"
$pgPsql = Join-Path $pgBinDir "psql.exe"
$pgIsReady = Join-Path $pgBinDir "pg_isready.exe"
$pgLog = Join-Path $PSScriptRoot "bin\pg.log"
$pgPort = if ($env:PG_PORT) { $env:PG_PORT.Trim() } elseif ($env:PGPORT) { $env:PGPORT.Trim() } else { "5432" }
$pgPassword = if ($env:PGPASSWORD) { $env:PGPASSWORD } elseif ($env:PG_PASSWORD) { $env:PG_PASSWORD } else { "postgres" }

$envFile = Join-Path $PSScriptRoot ".env"
if (Test-Path $envFile) {
    foreach ($line in Get-Content $envFile) {
        if ($line -match '^PGPORT=(.*)$' -and -not $env:PG_PORT -and -not $env:PGPORT) {
            $pgPort = $Matches[1].Trim()
        }
        if ($line -match '^PGPASSWORD=(.*)$' -and -not $env:PGPASSWORD -and -not $env:PG_PASSWORD) {
            $pgPassword = $Matches[1]
        }
    }
}

if (-not (Test-Path $pgCtl) -or -not (Test-Path $pgPsql)) {
    Write-Error "PostgreSQL binaries not found at $pgBinDir. Run ./init.ps1 first."
    exit 1
}

& $pgIsReady -h 127.0.0.1 -p $pgPort | Out-Null
if ($LASTEXITCODE -eq 0) {
    Write-Host "PostgreSQL is already running and accepting connections on port $pgPort." -ForegroundColor Green
} else {
    Write-Host "Starting PostgreSQL..." -ForegroundColor Cyan
    Start-Process -FilePath $pgCtl `
        -ArgumentList "-D `"$pgData`" -l `"$pgLog`" start" `
        -NoNewWindow -Wait

    $ready = $false
    for ($i = 0; $i -lt 15; $i++) {
        & $pgIsReady -h 127.0.0.1 -p $pgPort | Out-Null
        if ($LASTEXITCODE -eq 0) {
            $ready = $true
            break
        }
        Start-Sleep -Seconds 1
    }

    if (-not $ready) {
        throw "PostgreSQL failed to respond within 15 seconds. Check $pgLog for details."
    }
    Write-Host "PostgreSQL started successfully and is accepting connections on port $pgPort." -ForegroundColor Green
}

$hadPgPasswordEnv = Test-Path Env:\PGPASSWORD
$savedPgPasswordEnv = $env:PGPASSWORD
$env:PGPASSWORD = $pgPassword
try {
    $existingDb = & $pgPsql -h 127.0.0.1 -p $pgPort -U postgres -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='gallery'"
    if ($LASTEXITCODE -ne 0) {
        throw "Could not check for the 'gallery' database."
    }
    if ($existingDb -and $existingDb.Trim() -eq "1") {
        Write-Host "Database 'gallery' is ready." -ForegroundColor Green
    } else {
        Write-Host "Creating database 'gallery'..." -ForegroundColor Cyan
        & $pgPsql -h 127.0.0.1 -p $pgPort -U postgres -d postgres -c "CREATE DATABASE gallery"
        if ($LASTEXITCODE -ne 0) {
            throw "Failed to create the 'gallery' database."
        }
        Write-Host "Database 'gallery' created." -ForegroundColor Green
    }
} finally {
    if ($hadPgPasswordEnv) { $env:PGPASSWORD = $savedPgPasswordEnv }
    else { Remove-Item Env:\PGPASSWORD -ErrorAction SilentlyContinue }
}
