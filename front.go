package main

import (
	"fmt"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/layout"
)

func addWidgetToTree(pointerWindow *fyne.Window, widgets []fyne.CanvasObject) {
	window := *pointerWindow
	position := float32(20)
	for _, widget := range widgets {
		widget.Move(fyne.NewPos(position, position))
		position += 20.0
		window.SetContent(widget)
	}
}

func main () {
	app := app.New()
	window := app.NewWindow("Hello world!")

	greeting := widget.NewLabel("Bienvenido al organizador de compras")
	createPurchaseButton := widget.NewButton("Crear compra", func() {
		fmt.Println("Creating purchase")
	})
	addStoreButton := widget.NewButton("Añadir negocio", func() {
		fmt.Println("Adding store")
	})

	//widgets := [] fyne.CanvasObject {greeting, createPurchaseButton, addStoreButton}
	//addWidgetToTree(&window, widgets)

	content := container.New(layout.NewGridLayout(2), greeting, createPurchaseButton, addStoreButton)
	window.SetContent(content)
	window.ShowAndRun()
}
