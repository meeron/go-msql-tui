package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	ModalNewConnection string = "new-connection"
)

var (
	tabIndex      int = 0
	pages         *tview.Pages
	app           *tview.Application
	tabIndexItems [3]tview.Primitive
)

func main() {
	app = tview.NewApplication()

	connections := tview.NewTreeView().SetBorder(true).SetTitle("Connections")
	connections.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'n' {
			pages.ShowPage(ModalNewConnection)
		}
		return swithTab(event)
	})

	queryEditor := tview.NewTextArea().SetBorder(true).SetTitle("Query editor")
	queryEditor.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return swithTab(event)
	})

	results := tview.NewBox().SetBorder(true).SetTitle("Results")
	results.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return swithTab(event)
	})

	tabIndexItems[0] = connections
	tabIndexItems[1] = queryEditor
	tabIndexItems[2] = results

	flex := tview.NewFlex().
		AddItem(connections, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(queryEditor, 0, 1, false).
			AddItem(results, 0, 3, false), 0, 2, false)

	newConnectionsModal := tview.NewForm().
		AddInputField("Name", "", 0, nil, nil).
		AddTextArea("Connection string", "", 0, 20, 0, nil).
		AddButton("Add", nil).
		AddButton("Close", func() {
			pages.HidePage(ModalNewConnection)
			app.SetFocus(connections)
		})
	newConnectionsModal.SetBorder(true).SetTitle("New connection").SetTitleAlign(tview.AlignLeft)

	pages = tview.NewPages().
		AddPage("main", flex, true, true).
		AddPage(ModalNewConnection, createModal(newConnectionsModal, 100, 28), true, false)

	if err := app.SetRoot(pages, true).SetFocus(tabIndexItems[tabIndex]).Run(); err != nil {
		panic(err)
	}
}

func createModal(item tview.Primitive, width, height int) tview.Primitive {
	return tview.NewGrid().
		SetColumns(0, width, 0).
		SetRows(0, height, 0).
		AddItem(item, 1, 1, 1, 1, 0, 0, true)
}

func swithTab(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyTab {
		tabIndex++

		if tabIndex > len(tabIndexItems)-1 {
			tabIndex = 0
		}

		app.SetFocus(tabIndexItems[tabIndex])
	}
	return event
}
