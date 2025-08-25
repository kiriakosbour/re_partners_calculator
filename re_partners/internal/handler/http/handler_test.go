package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"pack-calculator/internal/calculator"
	"pack-calculator/internal/store"
	"reflect"
	"testing"
)

func TestCalculatePacksHandler(t *testing.T) {
	initialPackSizes := []int{250, 500}
	dataStore := store.NewInMemoryStore(initialPackSizes)
	calcService := calculator.NewService()
	handler := NewPackHandler(dataStore, calcService)

	t.Run("valid request", func(t *testing.T) {
		reqBody := `{"items": 251}`
		req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(reqBody))
		w := httptest.NewRecorder()

		handler.CalculatePacks(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status OK; got %v", w.Code)
		}

		var resp map[string]map[int]int
		if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
			t.Fatalf("could not decode response: %v", err)
		}

		expected := map[int]int{500: 1}
		if !reflect.DeepEqual(resp["packs"], expected) {
			t.Errorf("expected packs %v; got %v", expected, resp["packs"])
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		reqBody := `{"items":}`
		req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(reqBody))
		w := httptest.NewRecorder()

		handler.CalculatePacks(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected status BadRequest; got %v", w.Code)
		}
	})
}

func TestUpdatePackSizesHandler(t *testing.T) {
	initialPackSizes := []int{250, 500}
	dataStore := store.NewInMemoryStore(initialPackSizes)
	calcService := calculator.NewService()
	handler := NewPackHandler(dataStore, calcService)

	reqBody := `{"sizes": [100, 200, 300]}`
	req := httptest.NewRequest(http.MethodPut, "/api/packs", bytes.NewBufferString(reqBody))
	w := httptest.NewRecorder()

	handler.UpdatePackSizes(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK; got %v", w.Code)
	}

	sizes, _ := dataStore.GetPackSizes()
	expectedSizes := []int{100, 200, 300}
	if !reflect.DeepEqual(sizes, expectedSizes) {
		t.Errorf("expected store to have sizes %v; got %v", expectedSizes, sizes)
	}
}
