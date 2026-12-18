package ui

import "github.com/rivo/tview"

func (w *Wizard) pageWelcome() tview.Primitive {
	tv := tview.NewTextView()
	tv.SetDynamicColors(true)
	tv.SetTextAlign(tview.AlignLeft)
	tv.SetText("nvimwiz\n\nChoose the tools and features you want in Neovim.\n\nStart with a preset, browse the available features, then Apply your choices. Your default setup stays separate from any Neovim configuration you already have.\n\nUse Tab to move, arrow keys to choose, and Enter to select.")
	tv.SetBorder(true)
	tv.SetTitle("Welcome")

	form := tview.NewForm()
	form.AddButton("Start", func() {
		w.gotoPage("settings")
	})
	form.AddButton("Updates", func() { w.gotoPage("updates") })
	form.AddButton("Quit", func() {
		w.stop()
	})
	form.SetButtonsAlign(tview.AlignCenter)

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	flex.AddItem(tv, 0, 1, false)
	flex.AddItem(form, 3, 0, true)
	return flex
}
