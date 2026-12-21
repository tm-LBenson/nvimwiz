package tasks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"nvimwiz/internal/catalog"
	"nvimwiz/internal/install"
	"nvimwiz/internal/nvimcfg"
	"nvimwiz/internal/profile"
)

type State struct {
	NvimPath string
	RgPath   string
	FdPath   string
}

type Task struct {
	Name string
	Run  func(ctx context.Context, st *State, log func(string)) error
}

func Plan(p profile.Profile, cat catalog.Catalog) []Task {
	p.Normalize(cat)
	plan := []Task{{Name: "Check requirements", Run: func(ctx context.Context, st *State, log func(string)) error {
		if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
			return fmt.Errorf("use Linux, macOS, or Windows with WSL")
		}
		required := []string{}
		if p.Features["config.lazysync"] {
			required = append(required, "git")
			if p.Features["core.treesitter"] {
				required = append(required, "cc", "curl", "tar")
			}
			if p.Features["lsp.typescript"] || p.Features["lsp.python"] || p.Features["lsp.web"] || p.Features["extra.emmet"] || p.Features["lsp.bash"] {
				required = append(required, "node", "npm")
			}
			if p.Features["lsp.go"] {
				required = append(required, "go")
			}
		}
		missing := []string{}
		for _, name := range required {
			if _, err := exec.LookPath(name); err != nil {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("install these requirements first: %s. See the README for commands for your computer", strings.Join(missing, ", "))
		}
		if p.Features["extra.html_preview"] {
			if _, err := exec.LookPath("cha"); err != nil && log != nil {
				log("HTML preview: install Chawan (cha) for the terminal pane. Browser preview works without it. See the README.")
			}
		}
		if p.Features["config.lazysync"] && !p.Features["install.neovim"] {
			bin, err := exec.LookPath("nvim")
			if err != nil {
				return fmt.Errorf("enable Neovim in the Install category to install it")
			}
			if err := install.CheckNeovim(ctx, bin); err != nil {
				return err
			}
		}
		return nil
	}}}

	if p.Features["install.neovim"] {
		plan = append(plan, Task{
			Name: "Install Neovim",
			Run: func(ctx context.Context, st *State, log func(string)) error {
				path, err := install.InstallNeovim(ctx, p.Verify, log)
				if err != nil {
					return err
				}
				st.NvimPath = path
				return nil
			},
		})
	}

	if p.Features["install.ripgrep"] {
		plan = append(plan, Task{
			Name: "Install ripgrep",
			Run: func(ctx context.Context, st *State, log func(string)) error {
				path, err := install.InstallRipgrep(ctx, p.Verify, log)
				if err != nil {
					return err
				}
				st.RgPath = path
				return nil
			},
		})
	}

	if p.Features["install.fd"] {
		plan = append(plan, Task{
			Name: "Install fd",
			Run: func(ctx context.Context, st *State, log func(string)) error {
				path, err := install.InstallFd(ctx, p.Verify, log)
				if err != nil {
					return err
				}
				st.FdPath = path
				return nil
			},
		})
	}

	if p.Features["install.treesitter"] {
		plan = append(plan, Task{Name: "Install syntax parser tools", Run: func(ctx context.Context, st *State, log func(string)) error {
			_, err := install.InstallTreeSitter(ctx, p.Verify, log)
			return err
		}})
	}

	if p.Features["config.write"] {
		plan = append(plan, Task{
			Name: "Write Neovim config",
			Run: func(ctx context.Context, st *State, log func(string)) error {
				_ = ctx
				_ = st
				return nvimcfg.Write(p, cat, log)
			},
		})
	}

	if p.Features["config.lazysync"] && p.Features["config.write"] {
		plan = append(plan, Task{
			Name: "Sync plugins",
			Run: func(ctx context.Context, st *State, log func(string)) error {
				bin := st.NvimPath
				if bin == "" {
					path, err := exec.LookPath("nvim")
					if err == nil {
						bin = path
					}
				}
				if bin == "" {
					return errors.New("nvim not found for plugin sync")
				}

				cfgDir, err := nvimcfg.ConfigDirForProfile(p)
				if err != nil {
					return err
				}
				headless := filepath.Join(cfgDir, "nvimwiz_headless_init.vim")

				syncCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
				defer cancel()
				cmd := exec.CommandContext(syncCtx,
					bin,
					"--headless",
					"-u", headless,
				)

				cmd.Env = append(os.Environ(), "NVIM_APPNAME="+p.EffectiveAppName())

				output := &lineOutput{log: log}
				cmd.Stdout = output
				cmd.Stderr = output
				err = cmd.Run()
				output.Flush()
				if syncCtx.Err() != nil {
					return fmt.Errorf("setup stopped: %w", syncCtx.Err())
				}
				return err
			},
		})
	}

	return plan
}

func RunFrom(ctx context.Context, plan []Task, st *State, start int, log func(string), progress func(done, total int)) (*State, int, error) {
	if st == nil {
		st = &State{}
	}
	total := len(plan)
	if start < 0 {
		start = 0
	}
	if start > total {
		start = total
	}
	for i := start; i < total; i++ {
		if err := ctx.Err(); err != nil {
			return st, i, err
		}
		t := plan[i]
		if log != nil {
			log("== " + t.Name + " ==")
		}
		if err := t.Run(ctx, st, log); err != nil {
			if log != nil {
				log("Error: " + err.Error())
			}
			return st, i, err
		}
		if progress != nil {
			progress(i+1, total)
		}
	}
	return st, -1, nil
}

func RunAll(ctx context.Context, plan []Task, log func(string), progress func(done, total int)) error {
	_, _, err := RunFrom(ctx, plan, nil, 0, log, progress)
	return err
}
