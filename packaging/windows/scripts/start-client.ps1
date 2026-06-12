$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$client = Join-Path $scriptDir "..\bin\kuntunet-client.exe"
$logLevel = $env:KUNTUNET_LOG_LEVEL
if ([string]::IsNullOrWhiteSpace($logLevel)) {
    $logLevel = "info"
}

if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_CLIENT_CONFIG)) {
    $args = @("-config", $env:KUNTUNET_CLIENT_CONFIG, "-log-level", $logLevel)
    if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_METRICS_ADDR)) {
        $args += @("-metrics", $env:KUNTUNET_METRICS_ADDR)
    }
    & $client @args
    exit $LASTEXITCODE
}

if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_SERVER_ADDR)) {
    Write-Error "KUNTUNET_SERVER_ADDR is required when KUNTUNET_CLIENT_CONFIG is not set"
    exit 1
}
if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_TOKEN)) {
    Write-Error "KUNTUNET_TOKEN is required when KUNTUNET_CLIENT_CONFIG is not set"
    exit 1
}
if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_TUNNEL_NAME)) {
    Write-Error "KUNTUNET_TUNNEL_NAME is required when KUNTUNET_CLIENT_CONFIG is not set"
    exit 1
}
if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_REMOTE_ADDR)) {
    Write-Error "KUNTUNET_REMOTE_ADDR is required when KUNTUNET_CLIENT_CONFIG is not set"
    exit 1
}
if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_LOCAL_ADDR)) {
    Write-Error "KUNTUNET_LOCAL_ADDR is required when KUNTUNET_CLIENT_CONFIG is not set"
    exit 1
}

$clientId = $env:KUNTUNET_CLIENT_ID
if ([string]::IsNullOrWhiteSpace($clientId)) {
    $clientId = $env:COMPUTERNAME
}
if ([string]::IsNullOrWhiteSpace($clientId)) {
    $clientId = "kuntunet-client"
}

$args = @(
    "-server", $env:KUNTUNET_SERVER_ADDR,
    "-token", $env:KUNTUNET_TOKEN,
    "-client-id", $clientId,
    "-name", $env:KUNTUNET_TUNNEL_NAME,
    "-remote", $env:KUNTUNET_REMOTE_ADDR,
    "-local", $env:KUNTUNET_LOCAL_ADDR,
    "-reconnect-min", $(if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_RECONNECT_MIN)) { "1s" } else { $env:KUNTUNET_RECONNECT_MIN }),
    "-reconnect-max", $(if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_RECONNECT_MAX)) { "30s" } else { $env:KUNTUNET_RECONNECT_MAX }),
    "-heartbeat", $(if ([string]::IsNullOrWhiteSpace($env:KUNTUNET_HEARTBEAT)) { "30s" } else { $env:KUNTUNET_HEARTBEAT }),
    "-log-level", $logLevel
)
if ($env:KUNTUNET_TLS -eq "true") {
    $args += "-tls"
}
if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_TLS_CA)) {
    $args += @("-tls-ca", $env:KUNTUNET_TLS_CA)
}
if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_TLS_SERVER_NAME)) {
    $args += @("-tls-server-name", $env:KUNTUNET_TLS_SERVER_NAME)
}
if ($env:KUNTUNET_TLS_INSECURE_SKIP_VERIFY -eq "true") {
    $args += "-tls-insecure-skip-verify"
}
if (-not [string]::IsNullOrWhiteSpace($env:KUNTUNET_METRICS_ADDR)) {
    $args += @("-metrics", $env:KUNTUNET_METRICS_ADDR)
}

& $client @args
