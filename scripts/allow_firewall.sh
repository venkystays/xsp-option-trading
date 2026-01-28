#!/bin/bash

BINARY_PATH="/Users/appa/projects/option-info/bin/server"

echo "Configuring MacOS Application Firewall for: $BINARY_PATH"

if [ ! -f "$BINARY_PATH" ]; then
    echo "Error: Binary not found at $BINARY_PATH"
    echo "Please build the server first: go build -o bin/server ./cmd/server/main.go"
    exit 1
fi

# Add the binary to the firewall
echo "Adding binary to firewall exception list..."
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --add "$BINARY_PATH"

# Allow incoming connections for this binary
echo "Unblocking binary..."
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --unblockapp "$BINARY_PATH"

echo "Done. You may need to restart the application for changes to take effect."
echo "Current Firewall Settings for this app:"
/usr/libexec/ApplicationFirewall/socketfilterfw --getappblocked "$BINARY_PATH"
