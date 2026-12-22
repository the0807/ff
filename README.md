# 🔍 ff - Flexible File Finder

[![CI](https://github.com/the0807/ff/actions/workflows/test.yml/badge.svg)](https://github.com/the0807/ff/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/the0807/ff)](https://github.com/the0807/ff/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Find files by name or by content, preview them, then jump to their directory or open them in your editor.
Press `TAB` to switch between the two searches. Everything `ff` needs is included.

<table>
  <tr>
    <td align="center"><b>Find Mode</b></td>
    <td align="center"><b>Grep Mode</b></td>
  </tr>
  <tr>
    <td><img src="assets/find.gif" alt="Find mode"></td>
    <td><img src="assets/grep.gif" alt="Grep mode"></td>
  </tr>
  <tr>
    <td align="center"><b>Change directory</b></td>
    <td align="center"><b>Open file</b></td>
  </tr>
  <tr>
    <td><img src="assets/cd.gif" alt="Changing directory"></td>
    <td><img src="assets/open.gif" alt="Opening a file"></td>
  </tr>
</table>


## 🚀 Installation

```bash
curl -fsSL https://raw.githubusercontent.com/the0807/ff/main/install.sh | bash
```

Then open a new terminal and run `ff`.

- Works on **macOS and Linux** (amd64 and arm64) with **Bash, Zsh and Fish**.
- The installer puts everything in `~/.config/ff/` and adds one line to your shell config, after making a backup.
  That line lets `ff` change the directory of your current shell.

> **Using the old shell script version (`ff.sh` or `ff.fish`)?** Run the same command. It replaces the old line in your
> shell config with the new one.

## 📖 Usage

`ff` searches the current directory and everything below it.

| Command     | Action                       |
| ----------- | ---------------------------- |
| `ff`        | Search by file name          |
| `ff grep`   | Search by file content       |
| `ff update` | Update to the latest release |
| `ff --help` | Show all commands            |

| Key                 | Action                                                         |
| ------------------- | -------------------------------------------------------------- |
| `TAB`               | Switch between Find and Grep mode, keeping your query          |
| `Enter`             | Go to the selected directory, or to the directory of the file  |
| `Ctrl-O`            | Open the file in your editor, at the matched line in Grep mode |
| `Ctrl-U` / `Ctrl-D` | Scroll the preview up / down                                   |
| `Esc` / `Ctrl-C`    | Exit                                                           |

For example, to fix a TODO: run `ff grep`, type `TODO`, select a line and press `Ctrl-O`.

Grep mode accepts regular expressions. It ignores case unless you type a capital letter.

## ⚙️ Configuration

Set these variables in your shell config (`export NAME=value`, or `set -gx NAME value` in Fish):

| Variable    | Example | Effect                                                                                           |
| ----------- | ------- | ------------------------------------------------------------------------------------------------ |
| `FF_EDITOR` | `nvim`  | Editor for `Ctrl-O`. Without it, `ff` uses VSCode (`code`) if available, then `$EDITOR`, then `vi` |
| `FF_ICONS`  | `1`     | Show icons in directory trees. Needs a [Nerd Font](https://www.nerdfonts.com/) in your terminal  |

## 🔄 Update and Uninstall

```bash
ff update                          # Update ff and its tools
bash ~/.config/ff/uninstall.sh     # Remove ff
```

`ff` never checks for updates by itself. It uses the network only when you run `ff update`.

The uninstaller removes `~/.config/ff/` and the line in your shell config, after making a backup.

## 🔧 Troubleshooting

**Enter prints a path instead of changing directory.** `ff` was started without its shell function. Run the
[install command](#-installation) again and open a new terminal.

**`Ctrl-O` opens the wrong editor.** Set `FF_EDITOR`, as described in [Configuration](#%EF%B8%8F-configuration).

**VSCode is installed but not used.** In VSCode, open the Command Palette, run
"Shell Command: Install 'code' command in PATH" and open a new terminal.

## 📦 Included Tools

`ff` is built on these excellent projects:

| Tool                                             | Used for                                |
| ------------------------------------------------ | --------------------------------------- |
| [fzf](https://github.com/junegunn/fzf)           | Interactive list (built into `ff`)      |
| [fd](https://github.com/sharkdp/fd)              | Searching by name                       |
| [ripgrep](https://github.com/BurntSushi/ripgrep) | Searching by content                    |
| [bat](https://github.com/sharkdp/bat)            | File previews with syntax highlighting  |
| [eza](https://github.com/eza-community/eza)      | Directory previews                      |

If `fd`, `rg`, `bat` or `eza` is already installed, `ff` uses your version. Otherwise it uses its own copy in
`~/.config/ff/bin/`, which is not added to your `PATH`.

## 🛠️ Building from Source

You need [Go](https://go.dev/dl/).

```bash
git clone https://github.com/the0807/ff.git
cd ff
mkdir -p ~/.config/ff
go build -o ~/.config/ff/ff .
```

This builds only `ff`. Install `fd`, `ripgrep`, `bat` and `eza` yourself, or `ff` falls back to `find`, `grep`, `cat`
and `tree`. Then add the line for your shell to its config file:

```bash
eval "$("$HOME/.config/ff/ff" init zsh)"          # ~/.zshrc
eval "$("$HOME/.config/ff/ff" init bash)"         # ~/.bashrc, or ~/.bash_profile on macOS
"$HOME/.config/ff/ff" init fish | source          # ~/.config/fish/config.fish
```

Run the tests with `go test ./...`.

## 🤝 Contributing

Bug reports, ideas and pull requests are welcome in [Issues](https://github.com/the0807/ff/issues) and
[Pull Requests](https://github.com/the0807/ff/pulls).

## 📄 License

[MIT](LICENSE). The included tools have their own licenses, listed in `~/.config/ff/THIRD_PARTY_LICENSES.txt`.
