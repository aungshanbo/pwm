#!/bin/bash
set -e
BINARY_NAME=pwm
INSTALL_PATH=/usr/local/bin
BASH_COMPLETION_PATH=/etc/bash_completion.d

echo "Building pwm..."
go build -o $BINARY_NAME main.go

echo "Installing binary..."
sudo cp $BINARY_NAME $INSTALL_PATH

echo "Installing bash completion..."
sudo $BINARY_NAME completion bash > $BASH_COMPLETION_PATH/$BINARY_NAME

echo "Done. Restart shell or run: source $BASH_COMPLETION_PATH/$BINARY_NAME"