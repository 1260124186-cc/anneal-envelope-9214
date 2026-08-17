package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/anneal-envelope/internal/audit"
	"github.com/example/anneal-envelope/internal/httpapi"
	"github.com/example/anneal-envelope/internal/recipe"
	"github.com/example/anneal-envelope/internal/service"
)

func TestAssessmentAndHistoryEndpoints(t *testing.T) {
	handler := httpapi.New(service.New(recipe.NewCatalog(), audit.NewLedger())).Routes()
	body := []byte(`{"id":"api-1","alloy":"in718","operator":"lab-b","points":[{"minute":0,"celsius":20},{"minute":30,"celsius":300}]}`)
	request := httptest.NewRequest(http.MethodPost, "/v1/assessments", bytes.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body = %s", response.Code, response.Body.String())
	}

	history := httptest.NewRequest(http.MethodGet, "/v1/history", nil)
	historyResponse := httptest.NewRecorder()
	handler.ServeHTTP(historyResponse, history)
	if historyResponse.Code != http.StatusOK || historyResponse.Body.String() == "[]\n" {
		t.Fatalf("GET history = %d %s", historyResponse.Code, historyResponse.Body.String())
	}
}
