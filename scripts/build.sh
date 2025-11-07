#!/bin/bash

# Script to build the notetaker application

set -e

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Build configuration
APP_NAME="notetaker"
OUTPUT_DIR="."
BUILD_FLAGS="-v"

echo -e "${YELLOW}Building notetaker application...${NC}\n"

# Clean old build if exists
if [ -f "$OUTPUT_DIR/$APP_NAME" ]; then
    echo -e "${BLUE}Cleaning old build...${NC}"
    rm -f "$OUTPUT_DIR/$APP_NAME"
fi

# Build the application
echo -e "${BLUE}Compiling...${NC}"
if go build $BUILD_FLAGS -o "$OUTPUT_DIR/$APP_NAME" .; then
    echo -e "\n${GREEN}✓ Build successful!${NC}"
    echo -e "${GREEN}Binary created at: ${OUTPUT_DIR}/${APP_NAME}${NC}"

    # Show binary info
    if [ -f "$OUTPUT_DIR/$APP_NAME" ]; then
        SIZE=$(du -h "$OUTPUT_DIR/$APP_NAME" | cut -f1)
        echo -e "${BLUE}Binary size: ${SIZE}${NC}"
    fi

    exit 0
else
    echo -e "\n${RED}✗ Build failed${NC}"
    exit 1
fi
