package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/signal-calibration/internal/httpapi"
	"github.com/example/signal-calibration/internal/service"
)

func TestEvaluateEndpoint(t *testing.T) {
	handler := httpapi.NewHandler(service.NewDemoService())
	request := httptest.NewRequest(http.MethodPost, "/v1/evaluations",
		bytes.NewBufferString(`{"id":"http-1","channel":"optical","value":100.4,"labels":["stable","dry"]}`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}
