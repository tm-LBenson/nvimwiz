package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/rivo/tview"
	"nvimwiz/internal/env"
	"nvimwiz/internal/install"
	"nvimwiz/internal/ui"
	"nvimwiz/internal/update"
	"nvimwiz/internal/version"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "--version", "version":
			fmt.Println("nvimwiz " + version.String())
			return nil
		case "--help", "-h", "help":
			fmt.Println("nvimwiz opens the setup wizard.\n\nCommands:\n  install          Copy the wizard to ~/.local/bin\n  --version        Show the installed version\n  --check-updates  Look for a newer nvimwiz release\n  --update         Download and install the latest release")
			return nil
		case "install":
			path, err := env.InstallWizard()
			if err != nil {
				return err
			}
			fmt.Println("Installed " + path + "\nRun this file to open the wizard.")
			return nil
		case "--check-updates", "--update":
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			info, err := update.Check(ctx, version.Version)
			if errors.Is(err, install.ErrNoRelease) {
				fmt.Println("No nvimwiz releases have been published yet.")
				return nil
			}
			if err != nil {
				return err
			}
			if !info.Available {
				fmt.Println("nvimwiz is up to date.")
				return nil
			}
			if args[0] == "--check-updates" {
				fmt.Println(info.Version + " is available. Run nvimwiz --update to install it.")
				return nil
			}
			return update.Install(ctx, info, func(s string) { fmt.Println(s) })
		default:
			return fmt.Errorf("unknown command %q; run nvimwiz --help", args[0])
		}
	}
	app := tview.NewApplication()
	wizard, err := ui.New(app)
	if err != nil {
		return err
	}
	return wizard.Run()
}
