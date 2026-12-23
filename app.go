package main

import "log"

func main() {
	err := InitializeDB()
	if err != nil {
		log.Fatal("Error: ", err)
		return
	}

	InitalizeGUI()
}
