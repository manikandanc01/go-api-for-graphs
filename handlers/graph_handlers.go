package handlers

import (
	"encoding/json"
	"net/http"

	"example.com/go_backend_project/dto"
	"example.com/go_backend_project/services"
)

type GraphHandler struct {
	graphService *services.GraphServices
}

func NewGraphHandler() *GraphHandler {
	graphService := services.NewGraphServices()
	return &GraphHandler{
		graphService: graphService,
	}
}

func (h *GraphHandler) GetGraphPaths(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only Post Method allowed", http.StatusMethodNotAllowed)
		return
	}

	var req dto.Request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	paths := h.graphService.FindAllGraphPaths(r.Context(),
		req.Edges, req.Start, req.End)

	resp := dto.Response{
		Paths: paths,
	}

	json.NewEncoder(w).Encode(resp)
}
