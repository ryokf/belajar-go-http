package main

import (
	"belajar-go-http/config"
	"belajar-go-http/controllers"
	"belajar-go-http/middleware"
	"fmt"
	"net/http"
)

func mainHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "server running")
}

func main() {
	config.ConnectDB()

	http.HandleFunc("/", mainHandler)
	http.HandleFunc("GET /user", controllers.JsonHandler)
	http.HandleFunc("POST /user", controllers.JsonPostHandler)
	http.HandleFunc("DELETE /user/{id}", controllers.JsonDeleteHandler)

	fmt.Println("Server berjalan di http://localhost:8080")

	middlewareRouter := middleware.Logger(http.DefaultServeMux)
	err := http.ListenAndServe(":8080", middlewareRouter)

	
	if err != nil {
		fmt.Println("Server gagal berjalan:", err)
	}
}