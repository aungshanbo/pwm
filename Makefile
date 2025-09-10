# Makefile for pwm CLI

BINARY_NAME=pwm
INSTALL_PATH=/usr/local/bin
BASH_COMPLETION_PATH=/etc/bash_completion.d

.PHONY: all build install uninstall completion

all: build

# Build the binary
build:
	go build -o $(BINARY_NAME) main.go

# Install the binary and bash completion
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)"
	sudo cp $(BINARY_NAME) $(INSTALL_PATH)
	@echo "Installing bash completion to $(BASH_COMPLETION_PATH)"
	sudo $(BINARY_NAME) completion bash > $(BASH_COMPLETION_PATH)/$(BINARY_NAME)
	@echo "Installation complete. Restart shell or run: source $(BASH_COMPLETION_PATH)/$(BINARY_NAME)"

# Uninstall binary and completion
uninstall:
	@echo "Removing $(BINARY_NAME) from $(INSTALL_PATH)"
	sudo rm -f $(INSTALL_PATH)
	@echo "Removing bash completion from $(BASH_COMPLETION_PATH)"
	sudo rm -f $(BASH_COMPLETION_PATH)/$(BINARY_NAME)
	@echo "Uninstallation complete."

# Generate bash completion script locally
completion:
	$(BINARY_NAME) completion bash > $(BINARY_NAME)_completion.sh
	@echo "Generated local completion file: $(BINARY_NAME)_completion.sh"
