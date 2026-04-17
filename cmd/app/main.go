package main

import (
	"log"
	"net/http"
	"stateless-api-calculator/internal/handler"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	r.Post("/add", handler.Add)
	r.Post("/divide", handler.Divide)
	r.Post("/divideWithLeftPart", handler.DivideWithLeftPart)
	r.Post("/multiply", handler.Multiply)
	r.Post("/substract", handler.Substract)
	r.Get("/", handler.Home)

	log.Printf("Server was started")

	http.ListenAndServe(":8080", r)
}
