# nvimwiz

Pick what you want in Neovim, then let the wizard install it. Browse themes, file explorers, search tools, code completion, language support, and other extras without editing configuration files.

nvimwiz runs in your terminal on macOS and Linux. On Windows, run it inside WSL. It does not need administrator access to install Neovim or its plugins.

## Before you start

You need an internet connection, Git, a C compiler, `curl`, and `tar`. The wizard downloads Neovim, ripgrep, fd, and the Tree-sitter tool used for syntax highlighting.

For language support:

| What you want to edit | Additional requirement |
| --- | --- |
| Lua | None |
| JavaScript, TypeScript, Python, HTML, CSS, JSON, Bash, or Emmet | Node.js with npm |
| Go | Go |

The wizard checks for missing requirements before installing anything. Language servers are installed for the languages you select.

### macOS

Open Terminal and install Apple's command-line tools:

```sh
xcode-select --install
```

Finish the installer window. This provides Git and a C compiler. macOS already includes `curl` and `tar`.

If you use [Homebrew](https://brew.sh), install Go to build nvimwiz. Add Node.js if you want any of the languages listed above:

```sh
brew install go node
```

### Ubuntu, Debian, or Ubuntu in WSL

```sh
sudo apt update
sudo apt install git build-essential curl tar unzip
```

Install a current Go release from [go.dev](https://go.dev/doc/install) if you are building nvimwiz. Install Node.js with npm if your chosen languages need it. For other Linux distributions, install the equivalent packages through your package manager.

In WSL, keep the installed setup in your Linux home directory. Some plugin installers cannot rename directories reliably on Windows-mounted drives such as `/mnt/c`.

## Get nvimwiz

### Build it once

Until a prebuilt version is published, use this method. You need Go 1.26 or newer. The build uses the patched toolchain named in `go.mod` and downloads it when needed.

```sh
git clone https://github.com/tm-LBenson/nvimwiz.git
cd nvimwiz
./build.sh
./dist/nvimwiz install
```

The last command copies the wizard to `~/.local/bin/nvimwiz`. Its Neovim files are included in that executable, so you can move or remove the source folder afterward.

Open the wizard:

```sh
~/.local/bin/nvimwiz
```

### Use a prebuilt download

When versions are published, they appear on the [Releases page](https://github.com/tm-LBenson/nvimwiz/releases). Choose the archive for your computer:

| Computer | Archive |
| --- | --- |
| Mac with Apple silicon | `nvimwiz_darwin_arm64.tar.gz` |
| Mac with an Intel processor | `nvimwiz_darwin_amd64.tar.gz` |
| Linux or WSL on Intel/AMD | `nvimwiz_linux_amd64.tar.gz` |
| Linux on ARM64 | `nvimwiz_linux_arm64.tar.gz` |

Extract the archive, open its folder in Terminal, and run `./nvimwiz install`. Then open `~/.local/bin/nvimwiz`. Prebuilt downloads do not require Go.

## Set up Neovim

1. Choose **Start**. Use Tab to move between controls, arrow keys to choose, and Enter to select. You can also use the mouse.
2. Keep **separate setup** selected for your first run. This keeps your existing Neovim configuration in place.
3. Choose a preset. These are starting selections inspired by other Neovim setups, not installations of those projects.
4. Choose **Next** and browse the feature categories. Select the theme, tools, and languages you want. Each item explains what it does.
5. Choose **Next**, review your choices, and select **Apply**. Leave the wizard open until it finishes. The first run can take several minutes.
6. Choose **Create launcher** when offered. With the default profile, open your new setup with:

```sh
~/.local/bin/nvimwiz-default
```

The name uses a hyphen: `nvimwiz-default`.

Inside Neovim, press Space, then `e` to open the file explorer. Space, then `ff` finds files, and Space, then `fg` searches their contents. Press `i` to type, Escape to stop typing, and type `:wq` followed by Enter to save and quit.

To change your setup later, reopen nvimwiz, select the same profile, change your choices, and select **Apply** again. **Profiles** lets you keep several setups. **Backups** lets you restore a previous configuration.

## Updates

Choose **Updates** on the welcome screen, then **Check for updates**. When a newer nvimwiz release is available, choose **Install update**. The wizard verifies the download before replacing itself. You do not need to pull or clone the repository again.

Close and reopen the wizard after updating. Select your saved profile and choose **Apply** to use the new configuration files. Your `user.lua` customizations are kept.

You can also check or update from Terminal:

```sh
~/.local/bin/nvimwiz --check-updates
~/.local/bin/nvimwiz --update
```

App updates become available when a release is published. Until the first release, the update screen says that none are available. To update Neovim and your selected plugins, use **Apply** in your saved setup.

## If something goes wrong

- **A command is not found:** use its full path, such as `~/.local/bin/nvimwiz-default`. To use just the command name, add `export PATH="$HOME/.local/bin:$PATH"` to your shell's startup file, then reopen Terminal.
- **A download or installation fails:** read the error in the Run screen, fix the missing requirement or connection, then choose **Retry failed**.
- **Neovim opens without your selected features:** launch `nvimwiz-default`, rather than the regular `nvim` command. The default configuration folder is `~/.config/nvimwiz-default`. Run Apply again after updating an older installation.
- **You want your old setup back:** open **Backups** in Settings. Applying a change backs up the previous configuration before replacing it.

## Where your files go

| File or tool | Default location |
| --- | --- |
| Wizard and launchers | `~/.local/bin` |
| Downloaded Neovim versions | `~/.local/share/nvimwiz/neovim` |
| Default separate configuration | `~/.config/nvimwiz-default` |
| Saved profiles | `~/.config/nvimwiz/profiles` |
| Configuration backups | `~/.config/nvimwiz/backups` |
| Your optional custom settings | `~/.config/nvimwiz-default/lua/nvimwiz/user.lua` |

The wizard follows `XDG_CONFIG_HOME` and `XDG_DATA_HOME` when set. Changing a profile's build name changes its configuration folder and launcher name.

Choosing **replace my regular setup** writes to `~/.config/nvim`. Managed mode replaces the startup configuration after making a backup. Integrate mode keeps your startup file; add `require("nvimwiz.loader")` to your `init.lua` to load the selected features.

## Development

Run `go test ./...`, `go vet ./...`, and `./build.sh` before sharing a change. The tests cover generated configurations, dependencies, backups, archive extraction, and app updates. Neovim startup checks run when Neovim is installed.

Add feature modules under `assets/nvim/lua/nvimwiz/modules` and register their full Lua names in `internal/catalog/catalog.go`. Keep installer tasks out of the Lua module list.

`./scripts/release.sh v0.1.0` builds the four release archives and a checksum file locally. The release workflow publishes those files when a version tag is pushed. Publishing a release is a separate maintainer action.

For isolated testing, `NVIMWIZ_BIN_DIR` changes the tools directory. Set the XDG directories as well to keep test configurations and downloads separate from your own setup.
