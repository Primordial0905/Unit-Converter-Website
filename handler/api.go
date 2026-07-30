package handler

import (
	"encoding/json"
	"net/http"
	"unit-converter/services"
)

type ConvertRequest struct {
	Category string  `json:"category"`
	From     string  `json:"from"`
	To       string  `json:"to"`
	Value    float64 `json:"value"`
}

type ConvertResponse struct {
	Result float64 `json:"result,omitempty"`
	Error  string  `json:"error,omitempty"`
}

func HandleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return 
	}

	var req ConvertRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendJSONResponse(w, 0, "Invalid JSON Format")
		return
	}

	var result float64

	switch req.Category {
	case "length":
		result, err = services.ConvertLength(req.Value, req.From, req.To)
	case "weight":
		result, err = services.ConvertWeight(req.Value, req.From, req.To)
	case "temperature":
		result, err = services.ConvertTemperature(req.Value, req.From, req.To)
	default:
		sendJSONResponse(w, 0, "Unknown conversion category")
		return
	}

	if err != nil {
		sendJSONResponse(w, 0, err.Error())
		return
	}

	sendJSONResponse(w, result, "")
}

func sendJSONResponse(w http.ResponseWriter, result float64, errMsg string) {
	w.Header().Set("Content-Type", "application/json")

	response := ConvertResponse{
		Result: result,
		Error:  errMsg,
	}

	json.NewEncoder(w).Encode(response)
}
