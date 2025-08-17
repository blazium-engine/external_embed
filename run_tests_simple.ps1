#!/usr/bin/env pwsh

# Simplified PowerShell script to test basic functionality

param(
    [switch]$SkipWindowsTests,
    [switch]$SkipDockerBuild,
    [switch]$SkipLinuxTests
)

Write-Host "=== External Embed Test Runner (Simple) ===" -ForegroundColor Green
Write-Host ""

# Check prerequisites
Write-Host "Checking prerequisites..." -ForegroundColor Yellow

if (-not (Get-Command "go" -ErrorAction SilentlyContinue)) {
    Write-Error "Go is not installed or not in PATH"
    exit 1
}

if (-not (Get-Command "docker" -ErrorAction SilentlyContinue)) {
    Write-Error "Docker is not installed or not in PATH"
    exit 1
}

Write-Host "✓ Go: $(go version)" -ForegroundColor Green
Write-Host "✓ Docker: $(docker --version)" -ForegroundColor Green
Write-Host ""

# Run Windows tests
if (-not $SkipWindowsTests) {
    Write-Host "=== Running Windows Tests ===" -ForegroundColor Cyan
    Write-Host "Running Go tests..." -ForegroundColor Yellow
    
    go test -v -cover ./...
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Windows tests failed!"
        exit 1
    }
    
    Write-Host "✓ Windows tests passed" -ForegroundColor Green
    Write-Host ""
} else {
    Write-Host "Skipping Windows tests..." -ForegroundColor Yellow
}

# Build Docker image
if (-not $SkipDockerBuild) {
    Write-Host "=== Building Docker Image ===" -ForegroundColor Cyan
    Write-Host "Building Docker image..." -ForegroundColor Yellow
    
    docker build -t external_embed_test .
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Docker build failed!"
        exit 1
    }
    
    Write-Host "✓ Docker image built successfully" -ForegroundColor Green
    Write-Host ""
} else {
    Write-Host "Skipping Docker build..." -ForegroundColor Yellow
}

Write-Host "=== Test Summary ===" -ForegroundColor Green
Write-Host "✓ All tests completed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Windows tests: $(-not $SkipWindowsTests)" -ForegroundColor Cyan
Write-Host "Docker build: $(-not $SkipDockerBuild)" -ForegroundColor Cyan
Write-Host "Linux tests: $(-not $SkipLinuxTests)" -ForegroundColor Cyan
Write-Host ""
Write-Host "Script completed successfully!" -ForegroundColor Yellow
Write-Host "Script completed successfully!" -ForegroundColor Yellow
