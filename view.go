package main

import (
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func LoadCreatePurchasePage(p_window *fyne.Window) *fyne.Container {
	window := *p_window
	returnButton := widget.NewButton("Volver", func() {
		page := LoadFrontPage(p_window)
		window.SetContent(page)
	})
	title := widget.NewLabel("Crea tu compra:")


	
	//fieldsNumber := 4
	form := &widget.Form{
		Items: []*widget.FormItem{
			{ Text: "Name: ", Widget: widget.NewEntry()},
			{ Text: "Price: ", Widget: widget.NewEntry() },
			{ Text: "Category: ", Widget: widget.NewEntry()},
			{ Text: "Store: ", Widget: widget.NewEntry()},
		},
		OnSubmit: func() {
			//CreatePurchase()
		},
	}

	header := container.NewVBox(returnButton, title)
	body := container.NewVBox(form)
	page := container.NewVBox(header, body)
	
	return page
}

func LoadAddProductPage(p_window *fyne.Window) *fyne.Container {
	window := *p_window

	returnButton := widget.NewButton("Volver", func() {
		page := LoadFrontPage(p_window)
		window.SetContent(page)
	})
	title := widget.NewLabel("Añade un producto")

	
	nameEntry := widget.NewEntry()
	priceEntry := widget.NewEntry()
	categoryEntry := widget.NewEntry()
	form := &widget.Form{
		Items: []*widget.FormItem{
			{ Text: "Name: ", Widget: nameEntry },
			{ Text: "Price: ", Widget: priceEntry },
			{ Text: "Category: ", Widget: categoryEntry },
		},
		OnSubmit: func() {
			input := ProductInput{ nameEntry.Text, priceEntry.Text, categoryEntry.Text }
			err := CreateProductController(input)
			if err != nil {
				log.Fatal(err)
				return
			}
		},
	}

	header := container.NewVBox(returnButton, title)
	body := container.NewVBox(form)
	page := container.NewVBox(header, body)
	
	return page
}

func LoadAddStorePage(p_window *fyne.Window) *fyne.Container{
	window := *p_window

	returnButton := widget.NewButton("Volver", func() {
		page := LoadFrontPage(p_window)
		window.SetContent(page)
	})
	title := widget.NewLabel("Añade una tienda")
	//accordion := widget.NewAccordion()

	
	//fieldsNumber := 4
	form := &widget.Form{
		Items: []*widget.FormItem{
			{ Text: "Name: ", Widget: widget.NewEntry()},
			{ Text: "Address: ", Widget: widget.NewEntry()},
			{ Text: "Products: ", Widget: widget.NewEntry()},
		},
		OnSubmit: func() {
			//CreateProduct()
		},
	}

	header := container.NewVBox(returnButton, title)
	body := container.NewVBox(form)
	page := container.NewVBox(header, body)
	
	return page
}

func LoadFrontPage(p_window *fyne.Window) *fyne.Container {
	window := *p_window
	productsButton := widget.NewButton("Products", func() {
		page := LoadAddProductPage(p_window)
		window.SetContent(page)
	})
	storesButton := widget.NewButton("Stores", func() {
		page := LoadAddStorePage(p_window)
		window.SetContent(page)
	})
	purchasesButton := widget.NewButton("Purchases", func() {
		fmt.Println("Entering create purchase page")
		page := LoadCreatePurchasePage(p_window)
		window.SetContent(page)
		
	})

	stack := container.NewStack(productsButton)
	stack2 := container.NewStack(storesButton)
	stack3 := container.NewStack(purchasesButton)
	body := container.New(layout.NewHBoxLayout(), stack, layout.NewSpacer(), stack2, layout.NewSpacer(), stack3)
	//body = container.New(layout.NewHBoxLayout(),productsButton, layout.NewSpacer(), storesButton, layout.NewSpacer(), purchasesButton)
	content := container.New(layout.NewVBoxLayout(), layout.NewSpacer(), body, layout.NewSpacer())
	
	paddedContent := container.New(layout.NewCustomPaddedLayout(0, 0, 20, 20), content)

	return paddedContent
}

func InitalizeGUI() {
	app := app.New()
	window := app.NewWindow("Hello world!")

	content := LoadFrontPage(&window)

	window.SetContent(content)
	window.ShowAndRun()
}
