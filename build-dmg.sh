#!/bin/bash

# Script to create a DMG file from the built .app bundle
# Usage: ./build-dmg.sh

set -e

APP_NAME="Pasty"
APP_BUNDLE="build/bin/${APP_NAME}.app"
DMG_NAME="${APP_NAME}.dmg"
DMG_PATH="build/bin/${DMG_NAME}"

# Check if .app bundle exists
if [ ! -d "$APP_BUNDLE" ]; then
    echo "Error: ${APP_BUNDLE} not found. Please build the application first with 'wails build -platform darwin'"
    exit 1
fi

# Create temporary directory for DMG contents
TEMP_DIR=$(mktemp -d)
trap "rm -rf $TEMP_DIR" EXIT

echo "Creating DMG package..."

# Copy .app bundle to temporary directory
cp -R "$APP_BUNDLE" "$TEMP_DIR/"

# Create Applications symlink (optional, but common practice)
ln -s /Applications "$TEMP_DIR/Applications"

# Create the DMG
echo "Creating disk image..."
hdiutil create -volname "$APP_NAME" \
    -srcfolder "$TEMP_DIR" \
    -ov -format UDZO \
    "$DMG_PATH"

echo "✓ DMG created successfully: $DMG_PATH"
echo "  Size: $(du -h "$DMG_PATH" | cut -f1)"

