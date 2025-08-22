package http

import (
	"encoding/json"
	"net/http"
	"pack-calculator/internal/calculator"
	"pack-calculator/internal/store"
	"sort"
)

type PackHandler struct {
	store      store.PackStore
	calculator calculator.Service
}

func NewPackHandler(s store.PackStore, c calculator.Service) *PackHandler {
	return &PackHandler{
		store:      s,
		calculator: c,
	}
}

type CalculationRequest struct {
	Items int `json:"items"`
}

type PackSizesUpdateRequest struct {
	Sizes []int `json:"sizes"`
}

func (h *PackHandler) GetPackSizes(w http.ResponseWriter, r *http.Request) {
	sizes, err := h.store.GetPackSizes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sort.Ints(sizes)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]int{"sizes": sizes})
}

func (h *PackHandler) UpdatePackSizes(w http.ResponseWriter, r *http.Request) {
	var req PackSizesUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Sizes) == 0 {
		http.Error(w, "Pack sizes cannot be empty", http.StatusBadRequest)
		return
	}

	uniqueSizes := make(map[int]struct{})
	var processedSizes []int
	for _, size := range req.Sizes {
		if size <= 0 {
			http.Error(w, "Pack sizes must be positive integers", http.StatusBadRequest)
			return
		}
		if _, exists := uniqueSizes[size]; !exists {
			uniqueSizes[size] = struct{}{}
			processedSizes = append(processedSizes, size)
		}
	}

	if err := h.store.SetPackSizes(processedSizes); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Pack sizes updated successfully"})
}

func (h *PackHandler) CalculatePacks(w http.ResponseWriter, r *http.Request) {
	var req CalculationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Items < 0 {
		http.Error(w, "Items must be a non-negative number", http.StatusBadRequest)
		return
	}

	packSizes, err := h.store.GetPackSizes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := h.calculator.Calculate(req.Items, packSizes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]map[int]int{"packs": result})
}
