package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeRejectsUnknownFields(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/", strings.NewReader(`{"sku":"A","unexpected":true}`))
	var payload struct {
		SKU string `json:"sku"`
	}
	if decode(recorder, request, &payload) {
		t.Fatal("expected unknown field to be rejected")
	}
	if recorder.Code != 400 {
		t.Fatalf("status = %d", recorder.Code)
	}
}
