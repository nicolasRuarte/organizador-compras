package main

import (
	"fmt"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2"
)

func LoadCreatePurchasePage() *fyne.Container {
	title := widget.NewLabel("Crea tu compra")
	entry := widget.NewEntry()

	form := &widget.Form{
		Items: []*widget.FormItem{
			{ Text: "Nombre: ", Widget: entry },
		},
	}

	header := container.NewVBox(title)
	body := container.NewVBox(form)
	page := container.NewVBox(header, body)
	
	return page
}

func LoadFrontPage(p_window *fyne.Window) *fyne.Container {
	window := *p_window
	greeting := widget.NewLabel("Bienvenido al organizador de compras")
	createPurchaseButton := widget.NewButton("Crear compra", func() {
		fmt.Println("Entering create purchase page")
		page := LoadCreatePurchasePage()
		window.SetContent(page)
		
	})
	addStoreButton := widget.NewButton("Añadir negocio", func() {
		fmt.Println("Entering add store page")
	})
	addProductButton := widget.NewButton("Añadir producto", func() {
		fmt.Println("Entering add product page")
	})

	header := container.New(layout.NewVBoxLayout(), greeting)
	body := container.New(layout.NewVBoxLayout(), createPurchaseButton, addStoreButton, addProductButton)
	content := container.New(layout.NewVBoxLayout(), header, body)

	return content
}

func main () {
	app := app.New()
	window := app.NewWindow("Hello world!")

	content := LoadFrontPage(&window)

	window.SetContent(content)
	window.ShowAndRun()
}
