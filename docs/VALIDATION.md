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

## Treesitter regression — December 18, 2026

The FileType hook reproduced the reported missing-parser error before the fix. The regression test now checks NvimTree, TelescopePrompt, TelescopeResults, unavailable parsers, parser-loading errors, and normal Lua highlighting.

With real plugins on Neovim 0.13.0, launch → pick project → select project opened the explorer and Telescope without errors. The explorer and find-files bindings also passed. `go test -race ./...`, `go vet ./...`, and the build passed.

The message-history export commands in the README were checked in Neovim.

## Native Mac testing — December 18, 2026

The installer and generated editor were run over SSH on an Apple silicon Mac
with macOS 27.2.1 and Neovim 0.13.0. Configurations, downloads, caches, language
servers, and test projects used temporary directories.

- A fresh default installation downloaded the tools, plugins, syntax parsers,
  and Lua language server. A second installation enabled every feature and
  installed the remaining parsers and language servers.
- The real terminal wizard completed Start → Settings → Features → Summary →
  Apply → Create launcher using the keyboard at 80 columns by 24 rows.
- The original dashboard → pick project → selection flow passed, along with
  the explorer and find-files bindings, without missing-parser errors.
- All 38 configuration cases passed: five presets, every theme, explorer,
  statusline and line-number option, and disabling each editor feature.
  These checks started Neovim with real plugins and checked the selected
  modules, appearance, and startup errors. NvimTree's internally suppressed
  cleanup error for an absent FileExplorer group was excluded from the error
  check; visible startup errors and error notifications still fail the check.
- Lua, TypeScript, Python, HTML, CSS, JSON, Bash, Go, and Emmet language servers
  attached to sample files. Emmet wrapping, Git signs, comment toggling,
  completion sources, automatic brackets, Harpoon add/menu/jump, the terminal,
  and the WhichKey menu passed.
- Managed configuration updates preserved and loaded `user.lua`. Restoring
  a backup loaded the original startup configuration. Integrate mode loaded
  both an existing `init.lua` and the selected features without overwriting
  user settings.
- Automated tests passed for profile cloning, renaming, selecting, deleting,
  and protection of the default profile. Keyboard tests covered every profile
  and backup manager button at 80 columns.
- `go test -race -count=1 ./...` and `go vet ./...` passed on macOS and Linux.
  The Mac run included replacing a running executable with a verified native
  update and successfully restarting the replacement. Checksum rejection and
  canceled installation behavior also passed.
- Both build scripts ran on the Mac. All four release archives passed checksum
  verification and binary-format checks; the extracted Mac ARM64 app ran and
  reported the expected version. Intel Mac and Linux ARM64 executables were
  cross-compiled, rather than run on those architectures.

Testing found and fixed missing keyboard access to footer controls, clipped
Settings buttons, help text lagging behind focus, Emmet's missing language-server
dependency, Harpoon's use of an event removed in Neovim 0.13, and release packaging
assuming Linux's checksum command. Syntax parser installation now limits parallel
jobs and explains how to retry after a download failure. One initial TSX download
timed out; retrying completed the full installation.

The public update endpoint has no release to install. A published-release update
cannot be checked until a release exists; verified replacement was tested with
a local release fixture. These fixes have not been committed or published.

## Complete wizard journeys — December 18, 2026

Fourteen UI tests passed natively on the Mac. They send keyboard and mouse
events through the wizard and check the saved files and resulting screens.
Additional runs drove the executable through a real SSH terminal at 80 columns
by 24 rows.

| Workflow | Checks that passed |
| --- | --- |
| Fresh setup | Install the standalone app, accept the default features, Apply, create a launcher, and launch the configured editor. Only the projects folder was changed to keep the test isolated. |
| Feature selection | Every feature's enable/disable or install/skip action, every choice option, all preset dropdown entries, mouse selection, Escape to cancel a picker, Save, and Summary. |
| Settings | Saved build name, projects folder, leader keys, verification setting, separate and regular targets, and managed and integrate modes. |
| Profiles | New, clone, rename inactive and active profiles, select, close, cancel deletion, confirm deletion, reject invalid names, names with spaces, and protect the default profile. |
| Backups | Create a backup during Apply, cancel Restore, confirm Restore, check the original file contents, retain a backup of the replaced setup, Refresh, and return to Settings. |
| Recovery | Missing requirements stop installation before writing configuration. A failed Apply can retry its failed step. Run again works. Cancel stops an active network request; changed choices can then be applied. Quit during Apply exits normally and keeps the existing configuration. |
| Updates | Check, cancel, reject a bad checksum, install a verified native executable, quit, restart the downloaded standalone app, and Apply the saved profile. Profile files and user.lua survived. The command-line check/update/restart flow also passed. |
| Editor | Real terminal dashboard → pick project → select project. Additional real-plugin checks covered dashboard refresh, canceled prompts, Explore, Enter on a project, creating a project, quitting the dashboard, and all four Telescope bindings. Live grep found the sample file's contents. |

The terminal update test used an isolated HTTPS release fixture. Its CA was
trusted only by the test process; no system or user trust settings were changed.
The final downloaded executable was the standalone Mac app. Public release
publication remains a separate, untested action.

The first fresh setup attempt failed while downloading Mason's registry. The
wizard displayed the failed step. Applying the saved setup again completed the
installation, and the launcher passed the editor checks. The registry download
failure was transient; it was retained in the test record.

These checks found and fixed additional interface issues: profile manager Close
could return to the wrong page after creating a profile; invalid names could
resolve to the default profile; Requirements Close was inaccessible by keyboard;
Retry could briefly be ignored after a failure; completion instructions could
extend off-screen; and Summary and Run logs could not be reached for keyboard
scrolling. Regression tests cover these paths.

The complete suite passed with the race detector, and vet and all four release
archive checksum checks passed. CI now supplies the native update fixture for
the executable-replacement and update-button tests. Temporary Mac installations
and the local release fixture were removed after validation.

## HTML preview — December 21, 2026

The optional HTML preview feature offers a Chawan terminal pane by default and
a separate full browser preview. No Node.js server or additional Neovim plugin
is needed for this feature. Chawan remains an optional system dependency;
without it, Go Live offers the browser preview.

- The native Mac wizard applied a saved profile with HTML preview selected,
  synchronized its plugins, and created a launcher in an isolated tools folder.
  The native catalog keyboard test also enabled and disabled every feature,
  including HTML preview, and checked the saved selections.
- A real SSH terminal on Apple silicon macOS 27.2.1, with Neovim 0.13.0 and
  Chawan 0.5.4, passed clicking Go Live, defaulting to the terminal pane, rendering
  exact red and green CSS colors, and leaving page scripts disabled. Saving HTML
  updated the displayed text; saving a nested stylesheet changed red to blue.
  Keyboard stop, reopen, and quitting Chawan passed without editor errors.
- Terminal lifecycle checks passed on the Mac and Linux with real Chawan:
  unsaved edits remained unsaved, the preview showed the saved source, saving
  refreshed it, editing focus stayed in the source window, and closing or wiping
  the pane stopped its job and removed its temporary files. Closing the pane
  kept a separately opened browser preview running. Stop and Neovim exit closed
  the shared server.
- Visible Windows Chrome, controlled through the personal direct-CDP client,
  loaded the real preview server through Neovim's browser-opening action. The
  test opener targeted this isolated Chrome profile. Page JavaScript and CSS
  ran, external changes to the HTML log refreshed the page, and saving HTML,
  CSS, and JavaScript in Neovim each refreshed the page.
  Browser title reads confirmed the changed text, computed colors, and script
  version. Stopping the preview closed the listening port.
- HTTP tests cover HTML logs with spaces, Unicode, percent signs and hash signs
  in their names; nested assets; streamed files larger than one chunk; HEAD;
  event-stream refresh; external source changes; missing files; invalid requests;
  incorrect Host headers; parent paths; symlinks outside the served folder; and
  cleanup when directory watching is unavailable. Source polling supplements
  directory notifications on mounted filesystems.

Testing found and fixed a blank terminal pane caused by Chawan startup timers;
refresh now uses a dedicated browser key binding. Browser connections also
receive the current revision so an update during connection setup is retained.
An initial temporary Mac
Chawan copy also needed its test library path corrected. Chawan and its
libraries were extracted only into the isolated test folder, without changing
the Mac's installed packages. Browser testing used the prescribed personal
Chrome profile; no WMI or Hyper-V discovery was used.

The requirements check correctly stopped Apply with the Mac's older Homebrew
Neovim 0.11.5. Enabling the wizard's Neovim installer downloaded 0.13.0 into the
temporary tools folder, after which Apply and the launcher checks passed.
The preview itself also passed its terminal checks on the older version.

The full Go suite passed with the race detector and a native update fixture.
The real Chawan tests ran, rather than being skipped. Vet, the standalone build,
and all four release archive checksums passed. The Mac checks used temporary
configuration, data, cache, state, tools, and project folders.

These checks do not turn terminal Neovim into an embedded Chromium browser.
Chawan provides the text-and-color pane; the normal browser provides full page
rendering. The terminal integration test runs when Chawan is on PATH and
otherwise reports a skip. No release has been published.
