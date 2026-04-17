package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"stateless-api-calculator/internal/calculator"
	"stateless-api-calculator/internal/model"
)

func handleError(w http.ResponseWriter, r *http.Request, req *model.CalcRequest) bool {
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		log.Print("Error occured: " + err.Error())
		return true
	}
	return false
}

func writeError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func Add(w http.ResponseWriter, r *http.Request) {
	var req model.CalcRequest
	if handleError(w, r, &req) {
		return
	}

	result := calculator.Add(req.A, req.B)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.CalcResponse{Result: result})
}

func Divide(w http.ResponseWriter, r *http.Request) {
	var req model.CalcRequest
	if handleError(w, r, &req) {
		return
	}

	result, err := calculator.Divide(req.A, req.B)

	if err != nil {
		writeError(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.CalcResponse{Result: result})
}

func DivideWithLeftPart(w http.ResponseWriter, r *http.Request) {
	var req model.CalcRequest
	if handleError(w, r, &req) {
		return
	}

	result, err := calculator.DivideWithLeftPart(int(req.A), int(req.B))

	if err != nil {
		writeError(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.CalcResponse{Result: float64(result)})
}

func Multiply(w http.ResponseWriter, r *http.Request) {
	var req model.CalcRequest
	if handleError(w, r, &req) {
		return
	}

	result := calculator.Multiply(req.A, req.B)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.CalcResponse{Result: result})
}

func Substract(w http.ResponseWriter, r *http.Request) {
	var req model.CalcRequest
	if handleError(w, r, &req) {
		return
	}

	result := calculator.Substract(req.A, req.B)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.CalcResponse{Result: result})
}

func Home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode("Welcome to Calculator API")
}
