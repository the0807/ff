#!/usr/bin/env bash
# Tests install.sh and uninstall.sh in temporary home directories.
# Usage: scripts/build-release.sh v0.0.0-test && test/install_test.sh
# dist/ must hold at least the archive for this system.
set -uo pipefail

cd "$(dirname "$0")/.."
ROOT="$PWD"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
FAILED=0

fail() { echo "  FAIL: $*"; FAILED=1; }
same() { cmp -s "$1" "$2" || { fail "$3"; diff "$1" "$2"; }; }

new_home() {
    HOME="$(mktemp -d "$WORK/home.XXXXXX")"
    export HOME
    mkdir -p "$HOME/.config/fish"
    unset ZDOTDIR
}

run_install() { # SHELL [BASE_URL]
    SHELL="/bin/$1" FF_BASE_URL="${2:-file://$ROOT/dist}" bash "$ROOT/install.sh" > "$HOME/log" 2>&1
}

run_uninstall() { echo y | SHELL="/bin/$1" bash "$ROOT/uninstall.sh" > "$HOME/log" 2>&1; }

config_of() {
    case "$1" in
        bash) if [ "$(uname)" = Darwin ]; then echo "$HOME/.bash_profile"; else echo "$HOME/.bashrc"; fi ;;
        zsh) echo "$HOME/.zshrc" ;;
        fish) echo "$HOME/.config/fish/config.fish" ;;
    esac
}

line_of() {
    case "$1" in
        fish) echo '"$HOME/.config/ff/ff" init fish | source' ;;
        *) echo "eval \"\$(\"\$HOME/.config/ff/ff\" init $1)\"" ;;
    esac
}

for shell in bash zsh fish; do
    ext=sh; [ "$shell" = fish ] && ext=fish

    echo "new install: $shell"
    new_home; config="$(config_of $shell)"; line="$(line_of $shell)"
    run_install $shell || { fail "install failed"; cat "$HOME/log"; }
    [ "$("$HOME/.config/ff/ff" --version)" = "ff v0.0.0-test" ] || fail "binary does not run"
    for tool in fd rg bat eza; do
        "$HOME/.config/ff/bin/$tool" --version > /dev/null || fail "$tool does not run"
    done
    [ -s "$HOME/.config/ff/THIRD_PARTY_LICENSES.txt" ] || fail "license notices are missing"
    [ -x "$HOME/.config/ff/uninstall.sh" ] || fail "uninstall.sh is missing"
    run_install $shell || fail "second install failed"
    [ "$(grep -cFx "$line" "$config")" = 1 ] || { fail "expected one config line"; cat "$config"; }
    if command -v $shell >/dev/null; then
        # The new config must define ff in a real shell.
        case $shell in
            fish) check='source $argv[1]; type -t ff'; want=function ;;
            zsh) check='source "$1"; whence -w ff'; want='ff: function' ;;
            bash) check='source "$1"; type -t ff'; want=function ;;
        esac
        case $shell in
            fish) got="$(fish --no-config -c "$check" "$config")" ;;
            zsh) got="$(zsh -f -c "$check" zsh "$config")" ;;
            bash) got="$(bash --norc -c "$check" bash "$config")" ;;
        esac
        [ "$got" = "$want" ] || fail "ff is not a function: $got"
    fi

    echo "upgrade from the shell version: $shell"
    new_home; config="$(config_of $shell)"
    printf '# first\nsource ~/.config/ff/ff.%s\nmiddle="a\\b"\nsource %s/.config/ff/ff.%s\n# last\n' $ext "$HOME" $ext > "$config"
    cp "$config" "$HOME/original"
    printf '# first\n%s\nmiddle="a\\b"\n# last\n' "$line" > "$HOME/expected"
    run_install $shell || fail "install failed"
    same "$HOME/expected" "$config" "config was not migrated"
    same "$HOME/original" "$(ls "$config".ff_backup_* | head -1)" "backup differs"

    echo "uninstall: $shell"
    printf '# first\nmiddle="a\\b"\n# last\n' > "$HOME/expected"
    printf 'source ~/.config/ff/ff.%s\n' $ext >> "$config"
    run_uninstall $shell || fail "uninstall failed"
    same "$HOME/expected" "$config" "config was not cleaned"
    [ ! -e "$HOME/.config/ff" ] || fail "install directory still exists"
done

echo "failed downloads"
for broken in checksum missing no-entry; do
    new_home
    dist="$WORK/dist-$broken"; cp -R dist "$dist"
    case $broken in
        checksum) for f in "$dist"/ff_*; do echo x >> "$f"; done ;;
        missing) rm "$dist"/ff_* ;;
        no-entry) : > "$dist/checksums.txt" ;;
    esac
    echo "# mine" > "$HOME/.zshrc"; cp "$HOME/.zshrc" "$HOME/original"
    run_install zsh "file://$dist" && fail "$broken: install succeeded"
    same "$HOME/original" "$HOME/.zshrc" "$broken: config changed"
    [ ! -e "$HOME/.config/ff/ff" ] || fail "$broken: binary was installed"
done

echo "bundled tools"
new_home
run_install zsh || fail "install failed"
mkdir -p "$HOME/tree/sub"; echo 'package main' > "$HOME/tree/sub/a.go"
# An empty PATH hides every installed tool.
preview="$(PATH=/nonexistent "$HOME/.config/ff/ff" __preview find "$HOME/tree")"
case "$preview" in *a.go*) ;; *) fail "eza was not used: $preview" ;; esac
icons="$(FF_ICONS=1 PATH=/nonexistent "$HOME/.config/ff/ff" __preview find "$HOME/tree")"
case "$icons" in *a.go*) ;; *) fail "eza failed with icons: $icons" ;; esac
[ "$icons" != "$preview" ] || fail "FF_ICONS=1 shows no icons"
preview="$(PATH=/nonexistent "$HOME/.config/ff/ff" __preview find "$HOME/tree/sub/a.go")"
case "$preview" in *$'\033['*) ;; *) fail "bat was not used: $preview" ;; esac
match="$(cd "$HOME/tree" && PATH=/nonexistent "$HOME/.config/ff/ff" __grep package)"
case "$match" in *"sub/a.go|1: package main") ;; *) fail "rg was not used: $match" ;; esac

echo "tool that cannot run on this system"
new_home
dist="$WORK/dist-broken-tool"; mkdir -p "$dist"
for archive in dist/ff_*.tar.gz; do
    files="$(mktemp -d "$WORK/files.XXXXXX")"
    tar -xzf "$archive" -C "$files"
    printf '#!/bin/sh\nexit 127\n' > "$files/bin/eza"
    tar -czf "$dist/$(basename "$archive")" -C "$files" ff bin uninstall.sh THIRD_PARTY_LICENSES.txt
done
(cd "$dist" && if command -v sha256sum >/dev/null; then sha256sum -- *; else shasum -a 256 -- *; fi > "$WORK/sums" && mv "$WORK/sums" checksums.txt)
run_install zsh "file://$dist" || fail "install failed"
[ ! -e "$HOME/.config/ff/bin/eza" ] || fail "broken eza was kept"
[ -x "$HOME/.config/ff/bin/fd" ] || fail "fd is missing"

echo "symlinked config"
new_home
mkdir "$HOME/dotfiles"; echo "# mine" > "$HOME/dotfiles/zshrc"
ln -s "$HOME/dotfiles/zshrc" "$HOME/.zshrc"
run_install zsh || fail "install failed"
[ -L "$HOME/.zshrc" ] || fail "install replaced the symlink"
grep -qFx "$(line_of zsh)" "$HOME/dotfiles/zshrc" || fail "target was not updated"
run_uninstall zsh || fail "uninstall failed"
[ -L "$HOME/.zshrc" ] || fail "uninstall replaced the symlink"
grep -q 'config/ff' "$HOME/dotfiles/zshrc" && fail "target was not cleaned"

echo "zsh with ZDOTDIR"
new_home
export ZDOTDIR="$HOME/zsh"; mkdir "$ZDOTDIR"
run_install zsh || fail "install failed"
grep -qFx "$(line_of zsh)" "$ZDOTDIR/.zshrc" || fail "ZDOTDIR was ignored"
[ ! -e "$HOME/.zshrc" ] || fail "wrote ~/.zshrc, which zsh does not read"
run_uninstall zsh || fail "uninstall failed"
grep -q 'config/ff' "$ZDOTDIR/.zshrc" && fail "ZDOTDIR was not cleaned"

if [ "$(uname)" = Darwin ]; then
    for file in .bash_profile .bash_login .profile; do
        echo "macOS login bash: $file"
        new_home
        echo "# mine" > "$HOME/$file"; echo "# rc" > "$HOME/.bashrc"
        run_install bash || fail "install failed"
        [ "$(bash -lc 'type -t ff' 2>/dev/null)" = function ] || fail "ff is missing in a login shell"
        grep -qFx "# mine" "$HOME/$file" || fail "content was lost"
        run_uninstall bash || fail "uninstall failed"
        grep -q 'config/ff' "$HOME/$file" && fail "$file was not cleaned"
    done
fi

echo "read-only config"
new_home
echo "# mine" > "$HOME/.zshrc"; chmod 444 "$HOME/.zshrc"
if [ -w "$HOME/.zshrc" ]; then
    echo "  skipped: running as root"
else
    run_install zsh || fail "install failed"
    grep -qF "$(line_of zsh)" "$HOME/log" || fail "no manual instructions"
    [ "$(cat "$HOME/.zshrc")" = "# mine" ] || fail "config changed"
fi

echo "unsupported shell"
new_home
run_install tcsh || fail "install failed"
[ -x "$HOME/.config/ff/ff" ] || fail "binary is missing"
grep -qF "$(line_of zsh)" "$HOME/log" || fail "no manual instructions"

[ $FAILED = 0 ] && echo "all install tests passed"
exit $FAILED
