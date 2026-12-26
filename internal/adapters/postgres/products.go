package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/domain"
)

const selectProduct = `SELECT id,sku,name,base_price,current_price,min_price,stock_quantity,competitor_price,version,revision FROM products WHERE id=$1`

func scanProduct(row pgx.Row) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.BasePrice, &p.CurrentPrice, &p.MinPrice, &p.StockQuantity, &p.CompetitorPrice, &p.Version, &p.Revision)
	return p, translate(err)
}

func (s *Repository) Product(ctx context.Context, id string) (domain.Product, error) {
	return scanProduct(s.db.QueryRow(ctx, selectProduct, id))
}

func (s *Repository) InsertProduct(ctx context.Context, p domain.Product) error {
	_, err := s.db.Exec(ctx, `INSERT INTO products(id,sku,name,base_price,current_price,min_price,stock_quantity,competitor_price,version) VALUES($1,$2,$3,$4,$4,$5,$6,$7,$8)`, p.ID, p.SKU, p.Name, p.BasePrice, p.MinPrice, p.StockQuantity, p.CompetitorPrice, p.Version)
	return err
}

func (s *Repository) Prices(ctx context.Context, ids []string) ([]application.Price, error) {
	rows, err := s.db.Query(ctx, `SELECT id,current_price,revision FROM products WHERE id=ANY($1::uuid[]) ORDER BY id`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[application.Price])
}
