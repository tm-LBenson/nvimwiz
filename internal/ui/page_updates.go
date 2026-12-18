package ui

import (
	"context"
	"errors"
	"github.com/rivo/tview"
	"nvimwiz/internal/install"
	"nvimwiz/internal/update"
	"nvimwiz/internal/version"
	"time"
)

func (w *Wizard) pageUpdates() tview.Primitive {
	status := tview.NewTextView().SetText("Your version: " + version.String() + "\n\nCheck for a newer nvimwiz release here. Updates include the wizard and its Neovim configuration.\n\nTo update your chosen plugins or Neovim itself, return to your setup and choose Apply.")
	status.SetBorder(true).SetTitle("Updates")
	var info update.Info
	busy := false
	buttons := tview.NewForm()
	buttons.AddButton("Check for updates", func() {
		if busy {
			return
		}
		busy = true
		status.SetText("Checking for updates...")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			result, err := update.Check(ctx, version.Version)
			w.app.QueueUpdateDraw(func() {
				busy = false
				info = result
				if errors.Is(err, install.ErrNoRelease) {
					status.SetText("No nvimwiz releases have been published yet. Your saved setups are ready to use.")
					return
				}
				if err != nil {
					status.SetText("Could not check for updates: " + err.Error())
					return
				}
				if !info.Available {
					status.SetText("nvimwiz is up to date.\nYour version: " + version.String())
					return
				}
				status.SetText("A new version is available: " + info.Version + "\n\nChoose Install update, then close and reopen the wizard. Apply your saved setup to use the updated configuration.\n\nYour profiles and user.lua customizations will be kept.")
			})
		}()
	})
	buttons.AddButton("Install update", func() {
		if busy {
			return
		}
		if !info.Available {
			w.message("Updates", "Check for updates first.")
			return
		}
		w.confirm("Install update", "Install nvimwiz "+info.Version+"?", func() {
			busy = true
			status.SetText("Downloading the update...")
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()
				err := update.Install(ctx, info, nil)
				w.app.QueueUpdateDraw(func() {
					busy = false
					if err != nil {
						status.SetText("Could not install the update: " + err.Error())
						return
					}
					info.Available = false
					status.SetText("Update installed. Close and reopen nvimwiz, then Apply your saved setup to use the updated configuration.")
				})
			}()
		})
	})
	buttons.AddButton("Back", func() {
		if !busy {
			w.gotoPage("welcome")
		}
	})
	buttons.SetButtonsAlign(tview.AlignCenter)
	return tview.NewFlex().SetDirection(tview.FlexRow).AddItem(status, 0, 1, false).AddItem(buttons, 3, 0, true)
}
