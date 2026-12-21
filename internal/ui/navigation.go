package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func paneForm(pane tview.Primitive) *tview.Form {
	if pages, ok := pane.(*tview.Pages); ok {
		_, pane = pages.GetFrontPage()
	}
	form, _ := pane.(*tview.Form)
	return form
}

func (w *Wizard) tabBetween(root *tview.Flex, panes ...tview.Primitive) {
	root.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		if ev.Key() != tcell.KeyTab && ev.Key() != tcell.KeyBacktab {
			return ev
		}
		step := 1
		if ev.Key() == tcell.KeyBacktab {
			step = -1
		}
		current := -1
		for index, pane := range panes {
			if pane.HasFocus() {
				current = index
				break
			}
		}
		if current >= 0 {
			if form := paneForm(panes[current]); form != nil {
				item, button := form.GetFocusedItemIndex()
				if item >= 0 {
					if dropdown, ok := form.GetFormItem(item).(*tview.DropDown); ok && dropdown.IsOpen() {
						return ev
					}
				}
				index := item
				if button >= 0 {
					index = form.GetFormItemCount() + button
				}
				total := form.GetFormItemCount() + form.GetButtonCount()
				if step > 0 && index < total-1 || step < 0 && index > 0 {
					return ev
				}
			}
		}
		next := 0
		if current >= 0 {
			next = (current + step + len(panes)) % len(panes)
		} else if step < 0 {
			next = len(panes) - 1
		}
		if form := paneForm(panes[next]); form != nil {
			if step > 0 {
				form.SetFocus(0)
			} else {
				form.SetFocus(form.GetFormItemCount() + form.GetButtonCount() - 1)
			}
		}
		w.app.SetFocus(panes[next])
		return nil
	})
}
