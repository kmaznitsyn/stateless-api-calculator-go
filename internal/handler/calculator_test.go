package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"stateless-api-calculator/internal/model"
	"testing"
)

func TestAddRequest(t *testing.T) {
	tests := []struct {
		body       model.CalcRequest
		wantResult float64
		wantStatus int
	}{
		{model.CalcRequest{A: 10, B: 5}, 15, http.StatusOK},
		{model.CalcRequest{A: 1.5, B: 2.5}, 4, http.StatusOK},
		{model.CalcRequest{A: -2, B: -2}, -4, http.StatusOK},
	}

	for _, tt := range tests {
		body, _ := json.Marshal(tt.body)

		r := httptest.NewRequest(http.MethodPost, "/add", bytes.NewReader(body))
		w := httptest.NewRecorder()

		Add(w, r)

		if w.Code != tt.wantStatus {
			t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
		}

		var resp model.CalcResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Result != tt.wantResult {
			t.Errorf("result = %v, want %v", resp.Result, tt.wantResult)
		}
	}
}

func TestSubstractRequest(t *testing.T) {

}

func TestMultiplyRequest(t *testing.T) {

}

func TestDivideRequest(t *testing.T) {

}

func TestDivideRequestWithError(t *testing.T) {

}

func TestDivideWithRestRequest(t *testing.T) {

}

func TestDivideWithRestRequestWithError(t *testing.T) {

}
