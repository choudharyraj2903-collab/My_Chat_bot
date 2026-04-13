package main

import (
	"fmt"
	"net/http"

	"backend/config"
	"backend/db"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server Running Successfully!")
}

func main() {
	config.LoadEnv()
	db.ConnectDB()

	http.HandleFunc("/", handler)

	fmt.Println("Server running on port 8080...")
	http.ListenAndServe(":8080", nil)
}