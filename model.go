package main

import (
	"database/sql"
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
		id INTEGER 
		name TEXT NOT NULL,
		category TEXT,
		price REAL NOT NULL
	);
	`)
	if err != nil {
		return err
	}

	return err
}


func CreateProduct() {}

func ReadProduct() {}

func UpdateProduct() {}

func DeleteProduct() {}
