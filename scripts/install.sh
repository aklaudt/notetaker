#!/bin/bash

# Script to install the notetaker executable to the system

set -e

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
APP_NAME="notetaker"
SOURCE_BIN="./$APP_NAME"
INSTALL_DIR="/usr/local/bin"

# Check if running with sudo for system-wide install
if [ "$EUID" -eq 0 ]; then
    INSTALL_DIR="/usr/local/bin"
    INSTALL_TYPE="system-wide"
else
    # User-local install
    INSTALL_DIR="$HOME/.local/bin"
    INSTALL_TYPE="user-local"
fi

echo -e "${YELLOW}Installing notetaker...${NC}\n"

# Check if binary exists
if [ ! -f "$SOURCE_BIN" ]; then
    echo -e "${RED}✗ Error: Binary not found at $SOURCE_BIN${NC}"
    echo -e "${YELLOW}Please run ./scripts/build.sh first${NC}"
    exit 1
fi

# Create install directory if it doesn't exist
if [ ! -d "$INSTALL_DIR" ]; then
    echo -e "${BLUE}Creating install directory: $INSTALL_DIR${NC}"
    mkdir -p "$INSTALL_DIR"
fi

# Copy binary to install directory
echo -e "${BLUE}Installing $APP_NAME to $INSTALL_DIR (${INSTALL_TYPE})${NC}"
cp "$SOURCE_BIN" "$INSTALL_DIR/$APP_NAME"

# Make sure it's executable
chmod +x "$INSTALL_DIR/$APP_NAME"

echo -e "\n${GREEN}✓ Installation successful!${NC}"
echo -e "${GREEN}$APP_NAME installed to: $INSTALL_DIR/$APP_NAME${NC}"

# Check if install directory is in PATH
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
    echo -e "\n${YELLOW}⚠ Warning: $INSTALL_DIR is not in your PATH${NC}"

    if [ "$INSTALL_DIR" = "$HOME/.local/bin" ]; then
        echo -e "${YELLOW}Add the following to your ~/.bashrc or ~/.zshrc:${NC}"
        echo -e "${BLUE}export PATH=\"\$HOME/.local/bin:\$PATH\"${NC}"
    fi
else
    echo -e "\n${GREEN}You can now run: $APP_NAME${NC}"
fi

# Show installation info
echo -e "\n${BLUE}Installation type: ${INSTALL_TYPE}${NC}"
if [ "$INSTALL_TYPE" = "system-wide" ]; then
    echo -e "${BLUE}To uninstall: sudo rm $INSTALL_DIR/$APP_NAME${NC}"
else
    echo -e "${BLUE}To uninstall: rm $INSTALL_DIR/$APP_NAME${NC}"
fi
