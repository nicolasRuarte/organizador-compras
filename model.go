package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func InitializeDB() error {
	var err error
	db, err = sql.Open("sqlite", "test.db")
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	DROP TABLE IF EXISTS Products;
	DROP TABLE IF EXISTS Stores;
	DROP TABLE IF EXISTS Purchases;
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS Products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		category TEXT,
		price REAL NOT NULL
	);
	
	CREATE TABLE IF NOT EXISTS Stores (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		address TEXT NOT NULL
	);
	
	CREATE TABLE IF NOT EXISTS Products_Stores(
		storeId INTEGER NOT NULL,
		productId INTEGER NOT NULL
		FOREIGN KEY(productId) REFERENCES Products(id)
		FOREIGN KEY(storeId) REFERENCES Stores(id)
	);

	CREATE TABLE IF NOT EXISTS Purchase ();
	`)
	if err != nil {
		return err
	}

	return err
}

type ValidProduct struct {
	Name string
	Price float64
	Category string
}


func CreateProduct(newProduct ValidProduct) error {
	_, err := db.Exec(`
	INSERT INTO Products (name, category, price) VALUES (?, ?, ?)`, newProduct.Name, newProduct.Price, newProduct.Category)
	if err != nil {
		return err
	}
	
	fmt.Println("Producto creado con éxito")
	return nil
}

func ReadProduct() {}

func UpdateProduct() {}

func DeleteProduct() {}
