package catalog

import "sort"

type Feature struct {
	ID       string
	Category string
	Title    string
	Short    string
	Long     string
	Default  bool
	Requires []string
	Modules  []string
}

type ChoiceOption struct {
	ID      string
	Title   string
	Short   string
	Long    string
	Modules []string
}

type Choice struct {
	Key      string
	Category string
	Title    string
	Short    string
	Long     string
	Options  []ChoiceOption
	Default  string
}

type Preset struct {
	ID           string
	Title        string
	Short        string
	ModeledAfter string
	Links        []string
	Audience     string
	Tradeoffs    string
	Features     map[string]bool
	Choices      map[string]string
}

type Catalog struct {
	Features   map[string]Feature
	Choices    map[string]Choice
	Presets    map[string]Preset
	Categories []string
}

func Get() Catalog {
	cats := []string{"Install", "Core", "UI", "LSP", "Extras"}

	features := []Feature{
		{
			ID:       "install.neovim",
			Category: "Install",
			Title:    "Neovim",
			Short:    "Install or update Neovim.",
			Long: `What it does
- Downloads the Neovim stable release for your OS/arch.
- Installs it under ~/.local/nvim/<version>/bin/nvim.
- Keeps your system package manager install untouched.

Why you want it
- You get a consistent Neovim version for this setup.
- New users avoid distro packages that can lag behind.

How to verify
- Run: nvim --version
`,
			Default: true,
			Modules: []string{},
		},
		{
			ID:       "install.ripgrep",
			Category: "Install",
			Title:    "Ripgrep (rg)",
			Short:    "Fast text search used by Telescope.",
			Long: `What it does
- Installs ripgrep (rg) under ~/.local/bin.

Why you want it
- Telescope uses rg for fast project-wide searching (live_grep).
- Many plugins assume rg exists for text search.

Repo
- https://github.com/BurntSushi/ripgrep

How to verify
- Run: rg --version`,
			Default: true,
			Modules: []string{},
		},
		{
			ID:       "install.fd",
			Category: "Install",
			Title:    "fd",
			Short:    "Fast file finder used by Telescope.",
			Long: `What it does
- Installs fd under ~/.local/bin.

Why you want it
- Telescope uses fd for fast file picking (find_files).
- Much faster and nicer defaults than find.

Repo
- https://github.com/sharkdp/fd

How to verify
- Run: fd --version`,
			Default: true,
			Modules: []string{},
		},
		{
			ID: "install.treesitter", Category: "Install", Title: "Syntax parser tools",
			Short:   "Install the tool used to build syntax highlighting.",
			Long:    "Installs the Tree-sitter command-line tool for syntax highlighting. A C compiler must also be installed.",
			Default: false,
		},
		{
			ID:       "config.write",
			Category: "Core",
			Title:    "Write config",
			Short:    "Write the Neovim config for this profile.",
			Long: `What it does
- Copies the bundled Neovim config template.
- Writes generated config based on your preset, features, and choices.

Where it writes
- Target: system config
  - Writes to ~/.config/nvim
- Target: safe build
  - Writes to ~/.config/<build name>
  - Launch with NVIM_APPNAME=<build name> nvim

Why you want it
- This is the step that actually applies your selections.`,
			Default: true,
			Modules: []string{},
		},
		{
			ID:       "config.lazysync",
			Category: "Core",
			Title:    "Sync plugins",
			Short:    "Install/update plugins after writing the config.",
			Long: `What it does
- Runs Neovim headless.
- Triggers lazy.nvim to install/update plugins.

Why you want it
- First-time setup pulls down all plugins so Neovim is ready immediately.
- Updates can be done without manually opening Neovim.

If something fails
- If a download times out (504) or your network drops, use Retry.
- You can also run this later inside Neovim:
  - :Lazy sync

Repo
- https://github.com/folke/lazy.nvim`,
			Default:  true,
			Requires: []string{"config.write"},
			Modules:  []string{},
		},
		{
			ID:       "core.dashboard",
			Category: "Core",
			Title:    "Dashboard",
			Short:    "Start screen with quick actions.",
			Long: `What it does
- Shows a start screen when Neovim launches.
- Typically includes recent files, projects, and common actions.

Why you want it
- Great for beginners: you start with obvious next steps.
- Makes it feel more like an IDE landing page.

Tip
- If you prefer a blank start, disable it and you'll land in an empty buffer.`,
			Default: true,
			Modules: []string{"nvimwiz.modules.core.dashboard_projects"},
		},
		{
			ID:       "core.telescope",
			Category: "Core",
			Title:    "Telescope",
			Short:    "Fuzzy finder for files, text, help, etc.",
			Long: `What it does
- Adds Telescope pickers for files, grep, buffers, help, and more.

Why you want it
- This is the "VS Code Ctrl+P" experience in Neovim.
- It becomes the main way you jump around a project.

Dependencies
- ripgrep (rg) for live_grep
- fd for fast file searching

Repo
- https://github.com/nvim-telescope/telescope.nvim`,
			Default:  true,
			Requires: []string{"install.ripgrep", "install.fd"},
			Modules:  []string{"nvimwiz.modules.core.telescope"},
		},
		{
			ID:       "core.treesitter",
			Requires: []string{"install.treesitter"},
			Category: "Core",
			Title:    "Treesitter",
			Short:    "Better syntax highlighting and text objects.",
			Long: `What it does
- Uses Tree-sitter parsers for better highlighting and code awareness.
- Enables smarter indentation and additional text objects in many setups.

Why you want it
- Better highlighting than regex-based syntax.
- Makes editing feel more modern and IDE-like.

Repo
- https://github.com/nvim-treesitter/nvim-treesitter`,
			Default: true,
			Modules: []string{"nvimwiz.modules.core.treesitter"},
		},
		{
			ID:       "core.completion",
			Category: "Core",
			Title:    "Completion",
			Short:    "Autocomplete menu while you type.",
			Long: `What it does
- Adds completion UI (nvim-cmp).
- Adds snippet expansion (LuaSnip).
- Includes a large snippet collection (friendly-snippets).

Why you want it
- This is the biggest quality-of-life upgrade for VS Code users.
- Completion integrates with LSP so it feels like a modern IDE.

Repos
- https://github.com/hrsh7th/nvim-cmp
- https://github.com/L3MON4D3/LuaSnip
- https://github.com/rafamadriz/friendly-snippets`,
			Default: true,
			Modules: []string{"nvimwiz.modules.core.completion"},
		},
		{
			ID:       "lsp.core",
			Category: "LSP",
			Title:    "LSP core",
			Short:    "Language Server Protocol support.",
			Long: `What it does
- Enables Neovim's built-in LSP client.
- Adds common LSP keymaps and sensible defaults.

Why you want it
- Hover docs, go-to-definition, rename, references, diagnostics.
- This is what makes Neovim behave like an IDE.

Important note
- This config sets up the client. You still need language servers installed
  on your system for each language.

Repo
- https://github.com/neovim/nvim-lspconfig`,
			Default:  true,
			Requires: []string{"core.completion"},
			Modules:  []string{"nvimwiz.modules.lsp.core"},
		},
		{
			ID:       "lsp.go",
			Category: "LSP",
			Title:    "Go",
			Short:    "gopls config and Go tooling.",
			Long: `What it does
- Configures the Go language server (gopls) and common defaults.

What you still need
- Install gopls:
  - go install golang.org/x/tools/gopls@latest

Repo
- https://github.com/golang/tools/tree/master/gopls`,
			Default:  false,
			Requires: []string{"lsp.core"},
			Modules:  []string{},
		},
		{
			ID:       "lsp.python",
			Category: "LSP",
			Title:    "Python",
			Short:    "pyright config and Python tooling.",
			Long: `What it does
- Configures the Python language server (pyright).

What you still need
- Install pyright:
  - npm i -g pyright

Repo
- https://github.com/microsoft/pyright`,
			Default:  false,
			Requires: []string{"lsp.core"},
			Modules:  []string{},
		},
		{
			ID:       "lsp.typescript",
			Category: "LSP",
			Title:    "TypeScript/JavaScript",
			Short:    "tsserver config and web tooling.",
			Long: `What it does
- Configures TypeScript/JavaScript LSP.

What you still need
- Requires Node.js and a language server installed via npm.

Common servers
- typescript-language-server

Repo
- https://github.com/typescript-language-server/typescript-language-server`,
			Default:  false,
			Requires: []string{"lsp.core"},
			Modules:  []string{},
		},
		{
			ID:       "lsp.web",
			Category: "LSP",
			Title:    "Web (HTML/CSS/JSON)",
			Short:    "HTML/CSS/JSON language servers.",
			Long: `What it does
- Configures common web language servers:
  - html
  - cssls
  - jsonls

What you still need
- Requires Node.js and the servers installed via npm.

Tip
- Enable this if you want a VS Code-like HTML/CSS editing experience.

Repos
- https://github.com/hrsh7th/vscode-langservers-extracted
- https://github.com/microsoft/vscode-json-languageservice`,
			Default:  false,
			Requires: []string{"lsp.core"},
			Modules:  []string{},
		},
		{
			ID:       "lsp.bash",
			Category: "LSP",
			Title:    "Bash",
			Short:    "bash-language-server config.",
			Long: `What it does
- Configures bash-language-server.

What you still need
- Install the server:
  - npm i -g bash-language-server

Repo
- https://github.com/bash-lsp/bash-language-server`,
			Default:  false,
			Requires: []string{"lsp.core"},
			Modules:  []string{},
		},
		{
			ID:       "lsp.lua",
			Category: "LSP",
			Title:    "Lua",
			Short:    "lua-language-server config.",
			Long: `What it does
- Configures lua-language-server for editing Neovim configs and Lua projects.

Why you want it
- If you customize your config (or write Lua), this makes it much nicer.

What you still need
- Install lua-language-server using your package manager.

Repo
- https://github.com/LuaLS/lua-language-server`,
			Default:  true,
			Requires: []string{"lsp.core"},
			Modules:  []string{},
		},
		{
			ID:       "extra.gitsigns",
			Category: "Extras",
			Title:    "Git signs",
			Short:    "Git gutter signs and hunk actions.",
			Long: `What it does
- Shows git diff indicators in the sign column.
- Provides simple hunk actions (stage/reset/preview).

Why you want it
- Similar feedback to VS Code's source control gutter.

Repo
- https://github.com/lewis6991/gitsigns.nvim`,
			Default: true,
			Modules: []string{"nvimwiz.modules.extras.gitsigns"},
		},
		{
			ID:       "extra.autopairs",
			Category: "Extras",
			Title:    "Autopairs",
			Short:    "Auto-close brackets and quotes.",
			Long: `What it does
- Automatically inserts closing pairs like (), {}, "".

Why you want it
- Keeps typing flow fast, especially for beginners.

Repo
- https://github.com/windwp/nvim-autopairs`,
			Default: true,
			Modules: []string{"nvimwiz.modules.extras.autopairs"},
		},
		{
			ID:       "extra.whichkey",
			Category: "Extras",
			Title:    "Which-key",
			Short:    "Popup of available keybinds.",
			Long: `What it does
- Shows available keybinds as you start a key sequence.

Why you want it
- Huge beginner help: you don't need to memorize everything.
- It makes Neovim feel discoverable.

Repo
- https://github.com/folke/which-key.nvim`,
			Default: true,
			Modules: []string{"nvimwiz.modules.extras.whichkey"},
		},
		{
			ID:       "extra.comment",
			Category: "Extras",
			Title:    "Comment",
			Short:    "Toggle comments easily.",
			Long: `What it does
- Adds gc mappings to comment/uncomment code quickly.

Why you want it
- VS Code-style comment toggling.

Repo
- https://github.com/numToStr/Comment.nvim`,
			Default: false,
			Modules: []string{"nvimwiz.modules.extras.comment"},
		},
		{
			ID:       "extra.emmet",
			Category: "Extras",
			Title:    "Emmet",
			Short:    "HTML/CSS abbreviation expansion.",
			Long: `What it does
- Adds Emmet-style abbreviation expansion for HTML/CSS (and often JSX/TSX).
- Example: div>ul>li*3 then expand.

Why you want it
- This is a common "missing piece" for VS Code users.

Notes
- This is best paired with Web LSP enabled.

Repo
- https://github.com/olrtg/nvim-emmet`,
			Default:  false,
			Requires: []string{"lsp.core"},
			Modules:  []string{"nvimwiz.modules.extras.emmet"},
		},
		{
			ID:       "extra.harpoon",
			Category: "Extras",
			Title:    "Harpoon",
			Short:    "Quick file marking and navigation.",
			Long: `What it does
- Lets you "mark" files and jump between them instantly.

Why you want it
- Great for working across a handful of files repeatedly.
- Common workflow: mark your main files, then bounce between them.

Notes
- Keymaps are configured by the nvimwiz modules.
- If you want to change them, edit the Harpoon module config in the generated config.

Repo
- https://github.com/ThePrimeagen/harpoon`,
			Default: false,
			Modules: []string{"nvimwiz.modules.extras.harpoon"},
		},
		{
			ID:       "extra.terminal",
			Category: "Extras",
			Title:    "Terminal",
			Short:    "Toggle a terminal inside Neovim.",
			Long: `What it does
- Adds a toggleable terminal panel inside Neovim.

Why you want it
- Run tests, build, git, or a REPL without leaving Neovim.
- Makes the editor feel more like a full IDE.

Notes
- The terminal can be opened/closed with a keybind configured in the module.

Repo
- https://github.com/akinsho/toggleterm.nvim`,
			Default: false,
			Modules: []string{"nvimwiz.modules.extras.terminal"},
		},
		{
			ID:       "extra.html_preview",
			Category: "Extras",
			Title:    "HTML preview",
			Short:    "Go Live in a terminal pane or your web browser.",
			Long: `Preview HTML pages and colored HTML logs beside your code.

- Go Live opens a terminal browser pane using Chawan.
- Browser preview opens the same page in your normal web browser.
- Both previews refresh when you save HTML, CSS, or JavaScript.
- The Go Live button appears in the Lualine status bar for HTML files.

Keys
- Space hp: Go Live or stop the preview.
- Space hb: open the browser preview.
- Space hs: stop all previews.

Terminal preview needs Chawan (the cha command). On macOS, install it with brew install chawan. Browser preview works without Chawan or Node.js.

The terminal pane supports basic HTML/CSS colors and layout. Use the browser preview for full web-page rendering.`,
			Default: false,
			Modules: []string{"nvimwiz.modules.extras.html_preview"},
		},
	}

	choices := []Choice{

		{
			Key:      "core.linenumbers",
			Category: "Core",
			Title:    "Line numbers",
			Short:    "Absolute, relative, or off.",
			Long: `What it controls
- The line numbers shown on the left side of the editor.

Modes
- Absolute: shows real line numbers (like VS Code).
- Relative: shows distance from the cursor (helpful for Vim motions like 5j, 3k).
- Off: hides line numbers.

Tip
- If you're brand new to Vim motions, start with Absolute and switch to Relative later.`,
			Default: "relative",
			Options: []ChoiceOption{
				{
					ID:    "absolute",
					Title: "Absolute",
					Short: "Like VS Code: 1, 2, 3...",
					Long: `Feels familiar
- Matches VS Code default line numbers.

Tradeoffs
- You lose the “distance” hint that makes Vim motions faster.`,
					Modules: []string{},
				},
				{
					ID:    "relative",
					Title: "Relative",
					Short: "Shows distance from cursor.",
					Long: `Why pick it
- Helps with motions: 5j means “move down 5 lines”.
- Many Vim users prefer it once comfortable.

Tip
- The current line still shows its absolute number.`,
					Modules: []string{},
				},
				{
					ID:    "off",
					Title: "Off",
					Short: "Hide line numbers.",
					Long: `Why pick it
- Minimal UI.

Tradeoffs
- Some motions and debugging are harder without numbers.`,
					Modules: []string{},
				},
			},
		},
		{
			Key:      "ui.theme",
			Category: "UI",
			Title:    "Theme",
			Short:    "Pick a colorscheme.",
			Long: `What it controls
- The colorscheme used by Neovim.

How to think about it
- Pick the theme that feels easiest on your eyes.
- If you're coming from GitHub/VS Code, GitHub Dark is familiar.

Tip
- You can always switch later; this is a safe, reversible choice.`,
			Default: "tokyonight",
			Options: []ChoiceOption{
				{
					ID:    "tokyonight",
					Title: "TokyoNight",
					Short: "Dark theme with good contrast.",
					Long: `Why pick it
- Strong contrast and very popular defaults.
- Multiple built-in "styles" in many configs.

Repo
- https://github.com/folke/tokyonight.nvim`,
					Modules: []string{"nvimwiz.modules.ui.theme_tokyonight"},
				},
				{
					ID:    "catppuccin",
					Title: "Catppuccin",
					Short: "Pastel theme with many flavors.",
					Long: `Why pick it
- Soft/pastel look with multiple variants (latte/frappe/macchiato/mocha).
- Great if you want less harsh contrast.

Repo
- https://github.com/catppuccin/nvim`,
					Modules: []string{"nvimwiz.modules.ui.theme_catppuccin"},
				},
				{
					ID:    "gruvbox",
					Title: "Gruvbox",
					Short: "Classic warm retro theme.",
					Long: `Why pick it
- Warm, retro palette.
- Popular across Vim and terminal communities.

Repo
- https://github.com/ellisonleao/gruvbox.nvim`,
					Modules: []string{"nvimwiz.modules.ui.theme_gruvbox"},
				},
				{
					ID:    "github_dark",
					Title: "GitHub Dark",
					Short: "GitHub’s dark colorscheme.",
					Long: `Why pick it
- Familiar if you spend a lot of time on GitHub.
- Feels close to GitHub/VS Code styling.

Repo
- https://github.com/projekt0n/github-nvim-theme`,
					Modules: []string{"nvimwiz.modules.ui.theme_github"},
				},
				{
					ID:    "rose_pine",
					Title: "Rose Pine",
					Short: "Soft and elegant dark theme.",
					Long: `Why pick it
- Calm, low-contrast feel.
- Great for long sessions.

Repo
- https://github.com/rose-pine/neovim`,
					Modules: []string{"nvimwiz.modules.ui.theme_rose_pine"},
				},
				{
					ID:    "kanagawa",
					Title: "Kanagawa",
					Short: "Japanese-inspired theme.",
					Long: `Why pick it
- Nice balance of contrast and color.
- Very popular dark theme.

Repo
- https://github.com/rebelot/kanagawa.nvim`,
					Modules: []string{"nvimwiz.modules.ui.theme_kanagawa"},
				},
				{
					ID:    "none",
					Title: "None",
					Short: "Use Neovim defaults.",
					Long: `Why pick it
- You want the default Neovim look, with no theme plugin.

Tradeoffs
- You miss out on polished highlight groups many themes provide.`,
					Modules: []string{},
				},
			},
		},
		{
			Key:      "ui.explorer",
			Category: "UI",
			Title:    "File explorer",
			Short:    "Pick a file tree / explorer UI.",
			Long: `What it controls
- How you browse and open files from inside Neovim.

How to think about it
- If you want a VS Code-like sidebar, choose nvim-tree.
- If you want zero plugin overhead, choose netrw.

Tip
- Even with an explorer, many people primarily use Telescope for navigation.`,
			Default: "nvimtree",
			Options: []ChoiceOption{
				{
					ID:    "nvimtree",
					Title: "nvim-tree",
					Short: "Sidebar tree (VS Code-like).",
					Long: `Layout
- Usually a left-side panel you can toggle on/off.

Why pick it
- The closest mental model to VS Code's explorer.
- Easy to discover and use for beginners.

Tradeoffs
- Adds a plugin and some startup/runtime overhead compared to netrw.

Repo
- https://github.com/nvim-tree/nvim-tree.lua`,
					Modules: []string{"nvimwiz.modules.ui.explorer_nvimtree"},
				},
				{
					ID:    "netrw",
					Title: "netrw",
					Short: "Built-in explorer (no plugin).",
					Long: `Layout
- Built into Neovim. Opens in a normal buffer/window.

Why pick it
- Always available, simple, fast.
- Zero plugin dependencies.

Tradeoffs
- Less featureful and less "IDE-like" than a sidebar tree.

Docs
- :help netrw`,
					Modules: []string{"nvimwiz.modules.ui.explorer_netrw"},
				},
				{
					ID:    "none",
					Title: "None",
					Short: "No explorer plugin.",
					Long: `Why pick it
- You want a minimal setup.
- You plan to navigate mostly via Telescope (:Telescope find_files) or the terminal.

Tip
- You can still use :e, :Ex (netrw), and other built-ins.`,
					Modules: []string{},
				},
			},
		},
		{
			Key:      "ui.statusline",
			Category: "UI",
			Title:    "Status line",
			Short:    "Pick a status line plugin.",
			Long: `What it controls
- The information bar at the bottom of the Neovim window.

How to think about it
- If you want a polished, informative bar, choose lualine.
- If you want minimal/no plugin overhead, choose None.`,
			Default: "lualine",
			Options: []ChoiceOption{
				{
					ID:    "lualine",
					Title: "lualine",
					Short: "Popular Lua statusline.",
					Long: `Why pick it
- Widely used, fast, and very configurable.
- Commonly shows mode, git branch, diagnostics, file info, etc.

Repo
- https://github.com/nvim-lualine/lualine.nvim`,
					Modules: []string{"nvimwiz.modules.ui.statusline_lualine"},
				},
				{
					ID:    "none",
					Title: "None",
					Short: "Neovim defaults.",
					Long: `Why pick it
- You want to keep things simple.
- You prefer the built-in statusline and plan to customize later.`,
					Modules: []string{},
				},
			},
		},
	}

	presets := []Preset{
		{
			ID:           "kickstart",
			Title:        "Kickstart-like",
			Short:        "Minimal, beginner-friendly baseline.",
			ModeledAfter: "kickstart.nvim",
			Links: []string{
				"https://github.com/nvim-lua/kickstart.nvim",
			},
			Audience: `Beginners who want a minimal, understandable starting point.`,
			Tradeoffs: `Fewer plugins enabled out of the box.

Great if you want to learn what each piece does, but you may add extras later.`,
			Features: map[string]bool{
				"core.dashboard":  true,
				"core.telescope":  true,
				"core.treesitter": true,
				"core.completion": true,
				"lsp.core":        true,
				"lsp.lua":         true,
				"extra.whichkey":  true,
			},
			Choices: map[string]string{
				"ui.theme":      "tokyonight",
				"ui.explorer":   "nvimtree",
				"ui.statusline": "lualine",
			},
		},
		{
			ID:           "lazyvim",
			Title:        "LazyVim-like",
			Short:        "IDE-like baseline with common quality-of-life extras.",
			ModeledAfter: "LazyVim",
			Links: []string{
				"https://github.com/LazyVim/LazyVim",
			},
			Audience: `Users who want a more IDE-like default without doing a lot of setup.`,
			Tradeoffs: `More defaults and plugin behavior.

Feels great quickly, but there is more going on under the hood than a minimal preset.`,
			Features: map[string]bool{
				"core.dashboard":  true,
				"core.telescope":  true,
				"core.treesitter": true,
				"core.completion": true,
				"lsp.core":        true,
				"lsp.lua":         true,
				"extra.whichkey":  true,
				"extra.gitsigns":  true,
				"extra.autopairs": true,
			},
			Choices: map[string]string{
				"ui.theme":      "tokyonight",
				"ui.explorer":   "nvimtree",
				"ui.statusline": "lualine",
			},
		},
		{
			ID:           "astronvim",
			Title:        "AstroNvim-like",
			Short:        "Modular feel with strong UI defaults.",
			ModeledAfter: "AstroNvim",
			Links: []string{
				"https://github.com/AstroNvim/AstroNvim",
			},
			Audience: `Users who want a modular feel and strong UI defaults.`,
			Tradeoffs: `A bit more opinionated.

Great defaults, but you may want to tweak behavior as you learn what you like.`,
			Features: map[string]bool{
				"core.dashboard":  true,
				"core.telescope":  true,
				"core.treesitter": true,
				"core.completion": true,
				"lsp.core":        true,
				"lsp.lua":         true,
				"extra.whichkey":  true,
				"extra.gitsigns":  true,
				"extra.autopairs": true,
				"extra.comment":   true,
			},
			Choices: map[string]string{
				"ui.theme":      "tokyonight",
				"ui.explorer":   "nvimtree",
				"ui.statusline": "lualine",
			},
		},
		{
			ID:           "nvchad",
			Title:        "NvChad-like",
			Short:        "Fast, UI-forward, snappy experience.",
			ModeledAfter: "NvChad",
			Links: []string{
				"https://github.com/NvChad/NvChad",
			},
			Audience: `Users who want a fast, UI-forward Neovim experience.`,
			Tradeoffs: `Focuses on speed and UI polish.

Some defaults may feel more opinionated than a minimal setup.`,
			Features: map[string]bool{
				"core.dashboard":  true,
				"core.telescope":  true,
				"core.treesitter": true,
				"core.completion": true,
				"lsp.core":        true,
				"lsp.lua":         true,
				"extra.whichkey":  true,
				"extra.gitsigns":  true,
			},
			Choices: map[string]string{
				"ui.theme":      "github_dark",
				"ui.explorer":   "nvimtree",
				"ui.statusline": "lualine",
			},
		},
		{
			ID:           "lunarvim",
			Title:        "LunarVim-like",
			Short:        "Batteries-included preset with more extras enabled.",
			ModeledAfter: "LunarVim",
			Links: []string{
				"https://github.com/LunarVim/LunarVim",
			},
			Audience: `Users who want lots of features enabled out of the box.`,
			Tradeoffs: `More plugins and more behavior.

Great if you want an IDE feel immediately, but it can be a lot if you are brand new.`,
			Features: map[string]bool{
				"core.dashboard":  true,
				"core.telescope":  true,
				"core.treesitter": true,
				"core.completion": true,
				"lsp.core":        true,
				"lsp.lua":         true,
				"extra.whichkey":  true,
				"extra.gitsigns":  true,
				"extra.autopairs": true,
				"extra.comment":   true,
				"extra.harpoon":   true,
				"extra.terminal":  true,
				"extra.emmet":     true,
			},
			Choices: map[string]string{
				"ui.theme":      "tokyonight",
				"ui.explorer":   "nvimtree",
				"ui.statusline": "lualine",
			},
		},
	}

	cat := Catalog{
		Features:   map[string]Feature{},
		Choices:    map[string]Choice{},
		Presets:    map[string]Preset{},
		Categories: cats,
	}

	for _, f := range features {
		cat.Features[f.ID] = f
	}

	for _, c := range choices {
		sort.Slice(c.Options, func(i, j int) bool {
			return c.Options[i].Title < c.Options[j].Title
		})
		cat.Choices[c.Key] = c
	}

	for _, p := range presets {
		cat.Presets[p.ID] = p
	}

	return cat
}
