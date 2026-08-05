#!/bin/bash

set -e

echo "=================================="
echo "DNSEnumerator Setup"
echo "=================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

OLD_MODULE="github.com/PatrickZong/DNSEnumerator"
OLD_BINARY="dnsenumerator"
OLD_DOCKERFILE_BINARY="dnsenumerator"

# Try to detect the repository URL from git
DETECTED_REPO=""
if git remote get-url origin &>/dev/null; then
    REMOTE_URL=$(git remote get-url origin)
    # Convert SSH URL to HTTPS-style module path
    if [[ $REMOTE_URL == git@github.com:* ]]; then
        DETECTED_REPO=$(echo "$REMOTE_URL" | sed 's/git@github.com:/github.com\//' | sed 's/\.git$//')
    elif [[ $REMOTE_URL == https://github.com/* ]]; then
        DETECTED_REPO=$(echo "$REMOTE_URL" | sed 's/https:\/\///' | sed 's/\.git$//')
    fi
fi

# Prompt for the new module path
if [ -n "$DETECTED_REPO" ]; then
    echo -e "${YELLOW}Detected repository: ${DETECTED_REPO}${NC}"
    echo ""
    read -p "Press Enter to use this, or type a different module path: " USER_INPUT
    if [ -z "$USER_INPUT" ]; then
        NEW_MODULE="$DETECTED_REPO"
    else
        NEW_MODULE="$USER_INPUT"
    fi
else
    echo "Enter your Go module path (e.g., github.com/your-org/your-repo):"
    read -p "> " NEW_MODULE
fi

# Validate input
if [ -z "$NEW_MODULE" ]; then
    echo "Error: Module path cannot be empty"
    exit 1
fi

# Extract binary name from module path (last segment)
NEW_BINARY=$(basename "$NEW_MODULE")

echo ""
echo "Updating module path from:"
echo "  ${OLD_MODULE}"
echo "to:"
echo "  ${NEW_MODULE}"
echo ""
echo "Updating binary name from:"
echo "  ${OLD_BINARY}"
echo "to:"
echo -e "  ${BLUE}${NEW_BINARY}${NC}"
echo ""

# Update go.mod
echo "Updating go.mod..."
sed -i.bak "s|${OLD_MODULE}|${NEW_MODULE}|g" go.mod
rm go.mod.bak

# Update main.go
echo "Updating main.go..."
sed -i.bak "s|${OLD_MODULE}|${NEW_MODULE}|g" main.go
rm main.go.bak

# Update godel config for binary name
echo "Updating godel/config/dist-plugin.yml..."
sed -i.bak "s|${OLD_BINARY}:|${NEW_BINARY}:|g" godel/config/dist-plugin.yml
rm godel/config/dist-plugin.yml.bak

# Update Dockerfile
echo "Updating Dockerfile..."
sed -i.bak "s|${OLD_DOCKERFILE_BINARY}|${NEW_BINARY}|g" Dockerfile
rm Dockerfile.bak

# Update README.md with actual binary name
echo "Updating README.md..."
sed -i.bak "s|my-solution|${NEW_BINARY}|g" README.md
sed -i.bak2 "s|your-binary-name|${NEW_BINARY}|g" README.md
sed -i.bak3 "s|github.com/username/my-solution|${NEW_MODULE}|g" README.md
sed -i.bak4 "s|github.com/your-username/your-repo|${NEW_MODULE}|g" README.md
sed -i.bak5 "s|github.com/username/repo-name|${NEW_MODULE}|g" README.md
rm README.md.bak README.md.bak2 README.md.bak3 README.md.bak4 README.md.bak5 2>/dev/null || true

# Run go mod tidy to clean up
echo "Running go mod tidy..."
go mod tidy
go mod vendor

echo ""
echo -e "${GREEN}✓ Setup complete!${NC}"
echo ""
echo "Your project is now configured as:"
echo "  Module: ${NEW_MODULE}"
echo "  Binary: ${BLUE}${NEW_BINARY}${NC}"
echo ""
echo "Files updated:"
echo "  • go.mod"
echo "  • main.go"
echo "  • godel/config/dist-plugin.yml"
echo "  • Dockerfile"
echo "  • README.md (all examples now use '${NEW_BINARY}')"
echo ""
echo "Next steps:"
echo "  1. Test compilation: go run main.go hello --name \"Test\""
echo "  2. Build the project: ./godelw build"
echo "  3. Find your binary at: ./out/build/${NEW_BINARY}/0.0.0.dirty/<os>-<arch>/${NEW_BINARY}"
echo "  4. Run tests: ./godelw verify"
echo ""
read -p "Delete this setup script? (y/n) " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    rm -- "$0"
    echo -e "${GREEN}Setup script deleted.${NC}"
fi
