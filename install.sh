#!/usr/bin/env bash

set -e

# --- Colors for output ---
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# --- Installation configuration ---
INSTALL_DIR="$HOME/.config/ff"
BASE_URL="${FF_BASE_URL:-https://github.com/the0807/ff/releases/latest/download}"
BACKUP_SUFFIX=".ff_backup_$(date +%Y%m%d_%H%M%S)"

echo -e "${BLUE}╔════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   🔍 ff - Flexible File Finder Installer   ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════╝${NC}"
echo ""

fail() {
    echo -e "${RED}✗${NC} $1" >&2
    exit 1
}

# --- 1. Check the platform and optional tools ---
echo -e "${BLUE}[1/3]${NC} Checking environment..."

case "$(uname -s)" in
    Darwin) OS="darwin" ;;
    Linux) OS="linux" ;;
    *) fail "Unsupported system: $(uname -s) (macOS and Linux are supported)" ;;
esac
case "$(uname -m)" in
    x86_64 | amd64) ARCH="amd64" ;;
    arm64 | aarch64) ARCH="arm64" ;;
    *) fail "Unsupported processor: $(uname -m) (amd64 and arm64 are supported)" ;;
esac
BINARY="ff_${OS}_${ARCH}"
echo -e "${GREEN}✓${NC} Platform: $OS/$ARCH"

MISSING_TOOLS=()
for names in "fd fdfind" "rg" "bat batcat" "eza tree"; do
    found=0
    for name in $names; do
        if command -v "$name" >/dev/null 2>&1; then found=1; fi
    done
    if [ $found -eq 0 ]; then MISSING_TOOLS+=("${names%% *}"); fi
done
if [ ${#MISSING_TOOLS[@]} -gt 0 ]; then
    echo -e "${YELLOW}i${NC} Optional tools missing: ${MISSING_TOOLS[*]}"
    echo -e "  ${YELLOW}(Install these for better experience)${NC}"
fi

# --- 2. Download, verify and install ---
echo ""
echo -e "${BLUE}[2/3]${NC} Downloading ff..."

DOWNLOAD_DIR="$(mktemp -d)"
trap 'rm -rf "$DOWNLOAD_DIR"' EXIT

download() {
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL "$BASE_URL/$1" -o "$DOWNLOAD_DIR/$1"
    elif command -v wget >/dev/null 2>&1; then
        wget -qO "$DOWNLOAD_DIR/$1" "$BASE_URL/$1"
    else
        fail "Neither curl nor wget found."
    fi || fail "Download failed: $BASE_URL/$1"
}

checksum() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1"
    else
        shasum -a 256 "$1"
    fi | cut -d ' ' -f 1
}

FILES=("$BINARY" "uninstall.sh")
download checksums.txt
for file in "${FILES[@]}"; do
    download "$file"
    expected="$(awk -v name="$file" '$2 == name { print $1 }' "$DOWNLOAD_DIR/checksums.txt")"
    if [ -z "$expected" ] || [ "$expected" != "$(checksum "$DOWNLOAD_DIR/$file")" ]; then
        fail "Checksum mismatch: $file"
    fi
done
echo -e "${GREEN}✓${NC} Downloaded and verified"

mkdir -p "$INSTALL_DIR"
chmod 755 "$DOWNLOAD_DIR/$BINARY" "$DOWNLOAD_DIR/uninstall.sh"
mv -f "$DOWNLOAD_DIR/$BINARY" "$INSTALL_DIR/ff"
mv -f "$DOWNLOAD_DIR/uninstall.sh" "$INSTALL_DIR/uninstall.sh"
echo -e "${GREEN}✓${NC} Installed: $INSTALL_DIR/ff"

# --- 3. Update the shell config ---
echo ""
echo -e "${BLUE}[3/3]${NC} Updating shell configuration..."

init_line() {
    if [ "$1" = "fish" ]; then
        echo '"$HOME/.config/ff/ff" init fish | source'
    else
        echo "eval \"\$(\"\$HOME/.config/ff/ff\" init $1)\""
    fi
}

SHELL_NAME="$(basename "${SHELL:-unknown}")"
case "$SHELL_NAME" in
    zsh)
        SHELL_CONFIG="${ZDOTDIR:-$HOME}/.zshrc"
        ;;
    bash)
        SHELL_CONFIG="$HOME/.bashrc"
        if [ "$OS" = "darwin" ]; then
            # Terminals on macOS start login shells, which read only the
            # first of these files and not .bashrc.
            SHELL_CONFIG="$HOME/.bash_profile"
            for name in .bash_profile .bash_login .profile; do
                if [ -f "$HOME/$name" ]; then
                    SHELL_CONFIG="$HOME/$name"
                    break
                fi
            done
        fi
        ;;
    fish)
        SHELL_CONFIG="$HOME/.config/fish/config.fish"
        mkdir -p "$HOME/.config/fish"
        ;;
    *)
        echo -e "${YELLOW}⚠${NC} Could not detect a supported shell (Current: $SHELL_NAME)."
        echo "Add the line for your shell to its config file:"
        for name in bash zsh fish; do
            echo "  $name:"
            init_line "$name"
        done
        exit 0
        ;;
esac

# Replaces the lines of the old shell version with the new line, or appends
# the new line if there are none.
NEW_CONFIG="$DOWNLOAD_DIR/config"
if ! touch "$SHELL_CONFIG" 2>/dev/null || [ ! -w "$SHELL_CONFIG" ]; then
    echo -e "${YELLOW}⚠${NC} Cannot write to $SHELL_CONFIG"
    echo "ff is installed. To use it, add this line to your shell config:"
    echo "  $(init_line "$SHELL_NAME")"
    exit 0
fi
FF_LINE="$(init_line "$SHELL_NAME")" awk '
    BEGIN { line = ENVIRON["FF_LINE"] }
    $0 == line || /^[ \t]*(source|\.)[ \t].*\/\.config\/ff\/ff\.(sh|fish)["\047]?[ \t]*$/ {
        if (!done) print line
        done = 1
        next
    }
    { print }
    END {
        if (!done) {
            print ""
            print "# ff - Flexible File Finder"
            print line
        }
    }
' "$SHELL_CONFIG" > "$NEW_CONFIG"

if cmp -s "$NEW_CONFIG" "$SHELL_CONFIG"; then
    echo -e "${YELLOW}i${NC} Already configured in $SHELL_CONFIG"
else
    cp "$SHELL_CONFIG" "${SHELL_CONFIG}${BACKUP_SUFFIX}"
    echo -e "${GREEN}✓${NC} Created backup: ${SHELL_CONFIG}${BACKUP_SUFFIX}"
    # Write into the file instead of replacing it: it may be a symlink.
    cat "$NEW_CONFIG" > "$SHELL_CONFIG"
    echo -e "${GREEN}✓${NC} Updated $SHELL_CONFIG"
fi

# --- Success Message ---
echo ""
echo -e "${GREEN}╔════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║     ✓ Installation completed! 🎉       ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════╝${NC}"
echo ""
echo "Open a new terminal to start using ff, or run:"
echo -e "  ${BLUE}source $SHELL_CONFIG${NC}"
echo ""
echo "To update ff later:"
echo -e "  ${BLUE}ff update${NC}"
echo "To uninstall ff:"
echo -e "  ${BLUE}bash $INSTALL_DIR/uninstall.sh${NC}"
echo ""
