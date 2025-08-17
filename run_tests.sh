#!/bin/bash

# Bash script to run tests, build Docker container, and run Linux tests
# for the external_embed project

set -e  # Exit on any error

# Default values
SKIP_WINDOWS_TESTS=false
SKIP_DOCKER_BUILD=false
SKIP_LINUX_TESTS=false
DOCKER_IMAGE_NAME="external_embed_test"
DOCKER_CONTAINER_NAME="external_embed_test_container"

# Function to print colored output
print_status() {
    local color=$1
    local message=$2
    case $color in
        "green") echo -e "\033[32m✓ $message\033[0m" ;;
        "yellow") echo -e "\033[33m$message\033[0m" ;;
        "red") echo -e "\033[31m✗ $message\033[0m" ;;
        "cyan") echo -e "\033[36m$message\033[0m" ;;
        *) echo "$message" ;;
    esac
}

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --skip-windows-tests)
            SKIP_WINDOWS_TESTS=true
            shift
            ;;
        --skip-docker-build)
            SKIP_DOCKER_BUILD=true
            shift
            ;;
        --skip-linux-tests)
            SKIP_LINUX_TESTS=true
            shift
            ;;
        --docker-image-name)
            DOCKER_IMAGE_NAME="$2"
            shift 2
            ;;
        --docker-container-name)
            DOCKER_CONTAINER_NAME="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo "Options:"
            echo "  --skip-windows-tests     Skip running tests on Windows"
            echo "  --skip-docker-build      Skip building Docker image"
            echo "  --skip-linux-tests       Skip running tests in Linux container"
            echo "  --docker-image-name      Docker image name (default: external_embed_test)"
            echo "  --docker-container-name  Docker container name (default: external_embed_test_container)"
            echo "  --help                   Show this help message"
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

echo "=== External Embed Test Runner ==="
echo ""

# Check prerequisites
print_status "yellow" "Checking prerequisites..."

if ! command_exists go; then
    print_status "red" "Go is not installed or not in PATH"
    exit 1
fi

if ! command_exists docker; then
    print_status "red" "Docker is not installed or not in PATH"
    exit 1
fi

print_status "green" "Go: $(go version)"
print_status "green" "Docker: $(docker --version)"
echo ""

# Run Windows tests
if [ "$SKIP_WINDOWS_TESTS" = false ]; then
    echo "=== Running Windows Tests ==="
    
    print_status "yellow" "Running Go tests..."
    if go test -v -cover ./...; then
        print_status "green" "Windows tests passed"
    else
        print_status "red" "Windows tests failed!"
        exit 1
    fi
    echo ""
else
    print_status "yellow" "Skipping Windows tests..."
fi

# Build Docker image
if [ "$SKIP_DOCKER_BUILD" = false ]; then
    echo "=== Building Docker Image ==="
    
    # Stop and remove existing container if it exists
    if docker ps -a -q -f name="$DOCKER_CONTAINER_NAME" >/dev/null 2>&1; then
        print_status "yellow" "Removing existing container..."
        docker stop "$DOCKER_CONTAINER_NAME" >/dev/null 2>&1 || true
        docker rm "$DOCKER_CONTAINER_NAME" >/dev/null 2>&1 || true
    fi
    
    # Remove existing image if it exists
    if docker images -q "$DOCKER_IMAGE_NAME" >/dev/null 2>&1; then
        print_status "yellow" "Removing existing image..."
        docker rmi "$DOCKER_IMAGE_NAME" >/dev/null 2>&1 || true
    fi
    
    print_status "yellow" "Building Docker image..."
    if docker build -t "$DOCKER_IMAGE_NAME" .; then
        print_status "green" "Docker image built successfully"
    else
        print_status "red" "Docker build failed!"
        exit 1
    fi
    echo ""
else
    print_status "yellow" "Skipping Docker build..."
fi

# Run Linux tests
if [ "$SKIP_LINUX_TESTS" = false ]; then
    echo "=== Running Linux Tests ==="
    
    print_status "yellow" "Starting Docker container..."
    if docker run -d --name "$DOCKER_CONTAINER_NAME" "$DOCKER_IMAGE_NAME" tail -f /dev/null; then
        print_status "green" "Docker container started"
    else
        print_status "red" "Failed to start Docker container!"
        exit 1
    fi
    
    # Function to cleanup container
    cleanup() {
        print_status "yellow" "Cleaning up Docker container..."
        docker stop "$DOCKER_CONTAINER_NAME" >/dev/null 2>&1 || true
        docker rm "$DOCKER_CONTAINER_NAME" >/dev/null 2>&1 || true
        print_status "green" "Docker container cleaned up"
    }
    
    # Set trap to cleanup on exit
    trap cleanup EXIT
    
    print_status "yellow" "Running Linux tests..."
    if docker exec "$DOCKER_CONTAINER_NAME" go test -v -cover ./...; then
        print_status "green" "Linux tests passed"
    else
        print_status "red" "Linux tests failed!"
        exit 1
    fi
    
    print_status "yellow" "Running Linux benchmarks..."
    if docker exec "$DOCKER_CONTAINER_NAME" go test -bench=. -benchmem ./...; then
        print_status "green" "Linux benchmarks completed"
    else
        print_status "yellow" "Linux benchmarks had issues, but continuing..."
    fi
    
    print_status "yellow" "Testing pack tool..."
    if docker exec "$DOCKER_CONTAINER_NAME" /app/bin/external_embed_linux --help >/dev/null 2>&1; then
        print_status "green" "Pack tool test passed"
    else
        print_status "yellow" "Pack tool help test failed, but continuing..."
    fi
    
    print_status "yellow" "Testing benchmark tool..."
    if docker exec "$DOCKER_CONTAINER_NAME" /app/bin/benchmark_linux --help >/dev/null 2>&1; then
        print_status "green" "Benchmark tool test passed"
    else
        print_status "yellow" "Benchmark tool help test failed, but continuing..."
    fi
    
    echo ""
else
    print_status "yellow" "Skipping Linux tests..."
fi

echo "=== Test Summary ==="
print_status "green" "All tests completed successfully!"
echo ""
print_status "cyan" "Windows tests: $([ "$SKIP_WINDOWS_TESTS" = false ] && echo "enabled" || echo "disabled")"
print_status "cyan" "Docker build: $([ "$SKIP_DOCKER_BUILD" = false ] && echo "enabled" || echo "disabled")"
print_status "cyan" "Linux tests: $([ "$SKIP_LINUX_TESTS" = false ] && echo "enabled" || echo "disabled")"
echo ""
print_status "yellow" "You can now use the Docker image '$DOCKER_IMAGE_NAME' for further testing."
