package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type createProductRequest struct {
	SKU, Name           string
	BasePrice, MinPrice json.Number
	StockQuantity       int
	CompetitorPrice     json.Number
}

type recalculateRequest struct{ Reason string }

type batchRequest struct{ IDs []string }

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.UseNumber()
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil || d.Decode(new(any)) != io.EOF {
		writeError(w, 400, "invalid JSON payload")
		return false
	}
	return true
}
