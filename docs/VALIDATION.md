# Validation — December 17, 2026

The repaired build was checked locally before publication.

- `go test -race ./...` passed, including terminal navigation and Apply, generated startup, dependency selection, backup/restore, archive containment, launcher quoting, failed plugin startup, and verified executable replacement.
- `go vet ./...` passed.
- `govulncheck` reported no vulnerabilities with Go 1.27.5.
- A fresh isolated Linux installation downloaded verified Neovim 0.13.0, fd, and Tree-sitter assets, installed the default plugins and syntax parsers, and installed the Lua language server.
- Normal launch opened the project dashboard. The theme, explorer, completion, and Lua language server were checked in the running editor.
- Enabling the optional features installed the terminal, Harpoon, Emmet, and additional parsers and servers. TypeScript, Python, HTML, CSS, JSON, Bash, and Go servers attached to sample files.
- The app-update tests downloaded a local release fixture, rejected a bad checksum without changing the installed executable, and accepted a verified replacement. The real update endpoint correctly reported that no releases have been published.
- Intel and ARM64 archives were built for Linux and macOS. All four archive checksums, executable permissions, and binary formats were checked. The extracted Linux executable reported the expected release version.

macOS binaries were cross-compiled; the installer was not executed on a Mac. Windows support is through WSL. OneDrive-backed Windows storage exposed a Mason directory-rename limitation during testing; the complete installation passed on Linux storage, which is documented in the README.

Test installations and their temporary files were removed. No personal Neovim configuration was changed, and no release was published.
