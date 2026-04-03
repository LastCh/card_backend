param(
    [string]$CertPath = "build/certs/localhost.crt",
    [string]$KeyPath = "build/certs/localhost.key",
    [string]$RootCertPath = "build/certs/rootCA.crt",
    [string]$RootKeyPath = "build/certs/rootCA.key",
    [string]$OpenSSL = "openssl"
)

$ErrorActionPreference = "Stop"

New-Item -ItemType Directory -Force -Path (Split-Path -Parent $CertPath) | Out-Null
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $RootCertPath) | Out-Null

$serverCsrPath = Join-Path (Split-Path -Parent $CertPath) "localhost.csr"
$serialPath = Join-Path (Split-Path -Parent $RootCertPath) "rootCA.srl"
$extFile = "scripts/openssl-server.ext"

& $OpenSSL genrsa -out $RootKeyPath 4096
& $OpenSSL req -x509 -new -nodes -key $RootKeyPath -sha256 -days 1825 -out $RootCertPath -subj "/CN=Lab2 Root CA/O=Lab2 Transport Cards"

& $OpenSSL genrsa -out $KeyPath 2048
& $OpenSSL req -new -key $KeyPath -out $serverCsrPath -subj "/CN=localhost/O=Lab2 Transport Cards"
& $OpenSSL x509 -req -in $serverCsrPath -CA $RootCertPath -CAkey $RootKeyPath -CAcreateserial -out $CertPath -days 825 -sha256 -extfile $extFile

$serverPem = Get-Content $CertPath -Raw
$rootPem = Get-Content $RootCertPath -Raw
Set-Content $CertPath ($serverPem.TrimEnd() + "`r`n" + $rootPem)

Remove-Item $serverCsrPath -Force
if (Test-Path $serialPath) {
    Remove-Item $serialPath -Force
}

Write-Host "root CA certificate written to $RootCertPath"
Write-Host "root CA private key written to $RootKeyPath"
Write-Host "server certificate chain written to $CertPath"
Write-Host "server private key written to $KeyPath"
