package main

import (
	"errors"
	"strconv"
)

// Tendría que acá poner las interfaces (controladores) para cada operación CRUD de los kioscos, los productos y las compras

type ProductInput struct {
	Name string
	Price string
	Category string
}

func CreateProductController(product ProductInput) error {
	if product.Name == "" || product.Price == "" {
		return errors.New("El producto incluye algún campo obligatorio vacío")
	}

	price, err := strconv.ParseFloat(product.Price, 64)
	if err != nil {
		return err
	}

	validProduct := ValidProduct{product.Name, price, product.Category }
	err = CreateProduct(validProduct)
	if err != nil {
		return err
	}

	return nil
}

func ReadProductController() {}

func UpdateProductController() {}

func DeleteProductController() {}

func CreatePurchaseController() {}

func ReadPurchaseController() {}

func UpdatePurchaseController() {}

func DeletePurchaseController() {}
