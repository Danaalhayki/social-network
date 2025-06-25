package server

import (
	"fmt"
	"net/http"
)

// Home handler function
//
//	func HomeHandler(w http.ResponseWriter, r *http.Request) {
//		fmt.Fprintln(w, "Welcome to the Social Network!")
//	}
func Server() {
	fmt.Println("Server starting on http://localhost:8080/")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}
