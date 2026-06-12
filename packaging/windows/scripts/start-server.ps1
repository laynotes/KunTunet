$ErrorActionPreference = "Stop"

$controlAddr = $env:KUNTUNET_CONTROL_ADDR
if ([string]::IsNullOrWhiteSpace($controlAddr)) {
    $controlAddr = "0.0.0.0:7000"
}
$logLevel = $env:KUNTUNET_LOG_LEVEL
if ([string]::IsNullOrWhiteSpace($logLevel)) {
    $logLevel = "info"
}

if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_TOKEN) -and [string]::IsNullOrWhiteSpace($env:KUNTUNET_TOKEN_FILE)) {
    Write-Error "KUNTUNET_TOKEN or KUNTUNET_TOKEN_FILE is required"
    exit 1
}

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$server = Join-Path $scriptDir "..\bin\kuntunet-server.exe"
$args = @("-control", $controlAddr, "-log-level", $logLevel)

if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_TOKEN_FILE)) {
    $args += @("-token-file", $env:KUNTUNET_TOKEN_FILE)
} else {
    $args += @("-token", $env:KUNTUNET_TOKEN)
}
if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_TLS_CERT) -or -not [string]::IsNullOrWhiteSpace($env:KUNTUNET_TLS_KEY)) {
    $args += @("-tls-cert", $env:KUNTUNET_TLS_CERT, "-tls-key", $env:KUNTUNET_TLS_KEY)
}
if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_METRICS_ADDR)) {
    $args += @("-metrics", $env:KUNTUNET_METRICS_ADDR)
}

& $server @args
