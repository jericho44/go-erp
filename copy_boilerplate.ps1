# Copy boilerplates script for local execution
$ErrorActionPreference = "Stop"

$BackendSource = "C:\laragon\www\go-boilerplate"
$FrontendSource = "C:\laragon\www\boilerplate-react"
$Dest = Get-Item .

Write-Host "Creating backend/ and frontend/ directories..."
New-Item -ItemType Directory -Force -Path "$Dest\backend", "$Dest\frontend" | Out-Null

Write-Host "Copying backend files from $BackendSource to $Dest\backend..."
Get-ChildItem -Path $BackendSource -Exclude ".git" | ForEach-Object {
    Copy-Item -Path $_.FullName -Destination "$Dest\backend\" -Recurse -Force -Container
}

Write-Host "Copying frontend files from $FrontendSource to $Dest\frontend..."
Get-ChildItem -Path $FrontendSource -Exclude ".git" | ForEach-Object {
    Copy-Item -Path $_.FullName -Destination "$Dest\frontend\" -Recurse -Force -Container
}

Write-Host "Copy completed successfully!"
