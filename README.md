# pwm - Password Manager CLI

`pwm` is a command-line password manager written in Go.  
It securely stores, retrieves, and manages passwords for different services using a master password.

---

## Features

- Store encrypted passwords in SQLite
- Retrieve passwords interactively
- List all services
- Support multiple contexts (databases)
- Master password protection
- Shell autocompletion: Bash, Zsh, Fish, PowerShell
- Cross-platform: Linux, macOS, Windows (WSL)

---

## Installation

### Prerequisites

- Go 1.20+ installed
- Git installed

### Build and Install from Source


# Clone repository
git clone https://github.com/aungshanbo/pwm.git
cd pwm

# Build binary
make build

# Install globally
sudo make install

# Verify installation
pwm --help


Usage
Initialize Password Database
# Initialize new database for a context
pwm init --context swift

Add Password
pwm add --service jumphost --username user123 --password MySecret

Retrieve Password (Interactive)
pwm get --service jumphost
# You will be prompted for your master password

View and Switch Contexts
# View current context
pwm config view

# Switch context
pwm config use swift

List All Services
pwm get
# Without --service, it will show all services to choose from interactively

Autocompletion

pwm supports autocompletion for Bash, Zsh, Fish, and PowerShell.

Enable Bash Completion
# For current session
source <(pwm completion bash)

# Or save script permanently
pwm completion bash > ~/.pwm_completion.sh
echo "source ~/.pwm_completion.sh" >> ~/.bashrc
source ~/.bashrc

Enable Zsh Completion
pwm completion zsh > "${fpath[1]}/_pwm"
autoload -Uz compinit && compinit

Enable Fish Completion
pwm completion fish > ~/.config/fish/completions/pwm.fish

Enable PowerShell Completion
pwm completion powershell > pwm.ps1
. ./pwm.ps1

Examples
# Add a password for GitHub
pwm add --service github --username myuser --password SuperSecret123

# Retrieve password interactively
pwm get --service github

# Retrieve password without specifying service (choose interactively)
pwm get

# Switch database context
pwm config use personal