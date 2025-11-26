package main

import (
	"fmt"
	"net/http"

	"example.com/go_backend_project/handlers"
)

func main() {
	graphHandler := handlers.NewGraphHandler()
	http.HandleFunc("/find-paths", graphHandler.GetGraphPaths)

	fmt.Println("Server is Listening on the port 8080")
	http.ListenAndServe(":8080", nil)
}
