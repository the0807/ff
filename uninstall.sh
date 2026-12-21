#!/usr/bin/env bash

set -e

# --- Colors for output ---
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# --- Uninstallation configuration ---
INSTALL_DIR="$HOME/.config/ff"
BACKUP_SUFFIX=".ff_backup_$(date +%Y%m%d_%H%M%S)"

echo -e "${BLUE}╔════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   🗑️  ff - Flexible File Finder Uninstaller ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════╝${NC}"
echo ""

# --- 1. Confirmation prompt ---
echo -e "${YELLOW}⚠️  This will remove ff from your system.${NC}"
echo ""
echo "The following will be removed:"
echo "  - Installation directory: $INSTALL_DIR"
echo "  - Source lines from shell configuration files"
echo ""
read -p "Do you want to continue? [y/N] " -n 1 -r
echo ""

if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${BLUE}Uninstallation cancelled.${NC}"
    exit 0
fi

echo ""

# --- 2. Remove installation directory ---
echo -e "${BLUE}[1/3]${NC} Removing installation directory..."

if [ -d "$INSTALL_DIR" ]; then
    rm -rf "$INSTALL_DIR"
    echo -e "${GREEN}✓${NC} Removed: $INSTALL_DIR"
else
    echo -e "${YELLOW}i${NC} Directory not found: $INSTALL_DIR"
fi

# --- 3. Detect and clean shell configurations ---
echo ""
echo -e "${BLUE}[2/3]${NC} Cleaning shell configuration files..."

USER_SHELL=$(basename "$SHELL")
CLEANED_FILES=0

# Lines added by the current version and by the old shell version
FF_LINES='source.*/\.config/ff/ff\.(sh|fish)|/\.config/ff/ff" init |^# ff - Flexible File Finder$'

for config_file in "$HOME/.bashrc" "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile" \
    "$HOME/.zshrc" "${ZDOTDIR:-$HOME}/.zshrc" "$HOME/.config/fish/config.fish"; do
    if ! grep -qE "$FF_LINES" "$config_file" 2>/dev/null; then
        continue
    fi

    cp "$config_file" "${config_file}${BACKUP_SUFFIX}"
    echo -e "${GREEN}✓${NC} Created backup: ${config_file}${BACKUP_SUFFIX}"

    # Write into the file instead of replacing it: it may be a symlink.
    # grep fails when no lines are left, which is fine.
    grep -vE "$FF_LINES" "${config_file}${BACKUP_SUFFIX}" > "$config_file" || true

    echo -e "${GREEN}✓${NC} Cleaned: $config_file"
    CLEANED_FILES=$((CLEANED_FILES + 1))
done

if [ $CLEANED_FILES -eq 0 ]; then
    echo -e "${YELLOW}i${NC} No ff configuration found in shell config files"
fi

# --- 4. Final message ---
echo ""
echo -e "${BLUE}[3/3]${NC} Cleanup complete!"
echo ""
echo -e "${GREEN}╔════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║     ✓ Uninstallation completed! 🎉     ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════╝${NC}"
echo ""

if [ $CLEANED_FILES -gt 0 ]; then
    echo "Backup files created with suffix: ${BACKUP_SUFFIX}"
    echo ""
    echo "To complete the removal, restart your shell or run:"
    case "$USER_SHELL" in
        zsh)
            echo -e "  ${BLUE}source ~/.zshrc${NC}"
            ;;
        bash)
            echo -e "  ${BLUE}source ~/.bashrc${NC}"
            ;;
        fish)
            echo -e "  ${BLUE}source ~/.config/fish/config.fish${NC}"
            ;;
    esac
    echo ""
fi

echo "Thank you for using ff! 👋"
echo ""
