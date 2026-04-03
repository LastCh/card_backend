Local development TLS certificates will be stored here.

Generated with OpenSSL:
- rootCA.crt: root CA certificate. Import this into Windows Trusted Root Certification Authorities via MMC.
- rootCA.key: root CA private key. Keep private and do not install anywhere.
- localhost.crt: server certificate chain for Nginx (server certificate + root CA certificate).
- localhost.key: server private key for Nginx.

Generation flow:
1. Ensure `openssl` is installed and available in PATH.
2. Run `powershell -ExecutionPolicy Bypass -File .\scripts\generate-certs.ps1`.

Windows import flow:
1. Press Win+R and run `mmc`.
2. Add the `Certificates` snap-in for `Computer account`.
3. Import `build\certs\rootCA.crt` into `Trusted Root Certification Authorities -> Certificates`.
4. Restart the browser after import if it was already open.
