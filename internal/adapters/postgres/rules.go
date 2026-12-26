package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/qxblvde/Pricera/internal/domain"
)

func (s *Repository) Rules(ctx context.Context) ([]domain.Rule, error) {
	return readRules(ctx, s.db)
}

func readRules(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) ([]domain.Rule, error) {
	rows, err := q.Query(ctx, `SELECT id,name,type,priority,percentage,threshold,is_active FROM pricing_rules ORDER BY priority,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.Rule{}
	for rows.Next() {
		var r domain.Rule
		if err := rows.Scan(&r.ID, &r.Name, &r.Type, &r.Priority, &r.Percentage, &r.Threshold, &r.Active); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (s *Repository) InsertRule(ctx context.Context, r domain.Rule) error {
	_, err := s.db.Exec(ctx, `INSERT INTO pricing_rules(id,name,type,priority,percentage,threshold,is_active) VALUES($1,$2,$3,$4,$5,$6,$7)`, r.ID, r.Name, r.Type, r.Priority, r.Percentage, r.Threshold, r.Active)
	return err
}

func (s *Repository) UpdateRule(ctx context.Context, r domain.Rule) error {
	err := s.db.QueryRow(ctx, `UPDATE pricing_rules SET name=$2,type=$3,priority=$4,percentage=$5,threshold=$6,is_active=$7 WHERE id=$1 RETURNING id`, r.ID, r.Name, r.Type, r.Priority, r.Percentage, r.Threshold, r.Active).Scan(&r.ID)
	return translate(err)
}

func (s *Repository) DeleteRule(ctx context.Context, id string) error {
	return translate(s.db.QueryRow(ctx, "DELETE FROM pricing_rules WHERE id=$1 RETURNING id", id).Scan(&id))
}
