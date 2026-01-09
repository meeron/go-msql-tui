package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func main() {
	tabIndex := 0
	app := tview.NewApplication()

	connections := tview.NewTreeView().SetBorder(true).SetTitle("Connections")
	queryEditor := tview.NewTextArea().SetBorder(true).SetTitle("Query editor")
	results := tview.NewBox().SetBorder(true).SetTitle("Results")

	tabIndexItems := make([]tview.Primitive, 3)
	tabIndexItems[0] = connections
	tabIndexItems[1] = queryEditor
	tabIndexItems[2] = results

	flex := tview.NewFlex().
		AddItem(connections, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(queryEditor, 0, 1, false).
			AddItem(results, 0, 3, false), 0, 2, false)

	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			tabIndex++

			if tabIndex > len(tabIndexItems)-1 {
				tabIndex = 0
			}

			app.SetFocus(tabIndexItems[tabIndex])
		}
		return event
	})

	if err := app.SetRoot(flex, true).SetFocus(tabIndexItems[tabIndex]).Run(); err != nil {
		panic(err)
	}
}
