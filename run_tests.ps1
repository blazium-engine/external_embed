#!/usr/bin/env pwsh

# PowerShell script to run tests, build Docker container, and run Linux tests
# for the external_embed project

param(
    [switch]$SkipWindowsTests,
    [switch]$SkipDockerBuild,
    [switch]$SkipLinuxTests,
    [string]$DockerImageName = "external_embed_test",
    [string]$DockerContainerName = "external_embed_test_container"
)

Write-Host "=== External Embed Test Runner ===" -ForegroundColor Green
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
    
    docker build -t $DockerImageName .
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Docker build failed!"
        exit 1
    }
    
    Write-Host "✓ Docker image built successfully" -ForegroundColor Green
    Write-Host ""
} else {
    Write-Host "Skipping Docker build..." -ForegroundColor Yellow
}

# Run Linux tests
if (-not $SkipLinuxTests) {
    Write-Host "=== Running Linux Tests ===" -ForegroundColor Cyan
    Write-Host "Starting Docker container..." -ForegroundColor Yellow
    
    docker run -d --name $DockerContainerName $DockerImageName tail -f /dev/null
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to start Docker container!"
        exit 1
    }
    
    Write-Host "✓ Docker container started" -ForegroundColor Green
    
    try {
        Write-Host "Running Linux tests..." -ForegroundColor Yellow
        docker exec $DockerContainerName go test -v -cover ./...
        
        Write-Host "✓ Linux tests completed" -ForegroundColor Green
    } catch {
        Write-Error "Linux tests failed!"
        exit 1
    } finally {
        Write-Host "Cleaning up Docker container..." -ForegroundColor Yellow
        docker stop $DockerContainerName 2>$null
        docker rm $DockerContainerName 2>$null
        Write-Host "✓ Docker container cleaned up" -ForegroundColor Green
    }
    
    Write-Host ""
} else {
    Write-Host "Skipping Linux tests..." -ForegroundColor Yellow
}

Write-Host "=== Test Summary ===" -ForegroundColor Green
Write-Host "✓ All tests completed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Windows tests: $(-not $SkipWindowsTests)" -ForegroundColor Cyan
Write-Host "Docker build: $(-not $SkipDockerBuild)" -ForegroundColor Cyan
Write-Host "Linux tests: $(-not $SkipLinuxTests)" -ForegroundColor Cyan
Write-Host ""
Write-Host "You can now use the Docker image $DockerImageName for further testing." -ForegroundColor Yellow
    }
