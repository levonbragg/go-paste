$ErrorActionPreference = "Stop"

Write-Host "Building Go-Paste UI..."
go build -ldflags="-H windowsgui -s -w" -o GoPaste.exe ./cmd/ui
Copy-Item app.manifest GoPaste.exe.manifest



if (Test-Path GoPaste.exe) {
    Write-Host "GoPaste.exe created."
}

Write-Host "Build Complete!"


