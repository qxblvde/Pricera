package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/domain"
	"github.com/shopspring/decimal"
)

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	if !HasWriteAccess(r.Context()) {
		writeError(w, http.StatusForbidden, "write permission required")
		return
	}
	var req createProductRequest
	if !decode(w, r, &req) {
		return
	}
	basePrice, err := decimal.NewFromString(req.BasePrice.String())
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid base price")
		return
	}
	minPrice, err := decimal.NewFromString(req.MinPrice.String())
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid minimum price")
		return
	}
	var competitorPrice *decimal.Decimal
	if req.CompetitorPrice != "" {
		parsed, parseErr := decimal.NewFromString(req.CompetitorPrice.String())
		if parseErr != nil || !domain.ValidMoney(parsed) {
			writeError(w, http.StatusBadRequest, "invalid competitor price")
			return
		}
		competitorPrice = &parsed
	}
	p, err := s.pricing.CreateProduct(r.Context(), domain.Product{SKU: req.SKU, Name: req.Name, BasePrice: basePrice, MinPrice: minPrice, StockQuantity: req.StockQuantity, CompetitorPrice: competitorPrice})
	if errors.Is(err, application.ErrInvalid) {
		writeError(w, 400, "invalid product payload")
		return
	}
	if err != nil {
		writeError(w, 500, "could not create product")
		return
	}
	writeJSON(w, 201, p)
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, 400, "invalid product id")
		return
	}
	p, err := s.pricing.GetProduct(r.Context(), id)
	if errors.Is(err, application.ErrNotFound) {
		writeError(w, 404, "product not found")
		return
	}
	if err != nil {
		writeError(w, 500, "could not read product")
		return
	}
	writeJSON(w, 200, p)
}
