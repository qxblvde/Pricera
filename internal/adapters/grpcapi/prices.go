package grpcapi

import (
	"context"
	"errors"

	pb "github.com/qxblvde/Pricera/api/pricesv1"
	"github.com/qxblvde/Pricera/internal/adapters/auth"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/observability"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Prices struct {
	pb.UnimplementedPricesServer
	Reader application.PriceReader
	Auth   *auth.Auth
}

func (p *Prices) BatchGet(ctx context.Context, r *pb.BatchRequest) (*pb.BatchResponse, error) {
	ctx, span := observability.Tracer.Start(ctx, "Prices.BatchGet")
	defer span.End()
	h := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(h) != 1 || p.Auth.Parse(h[0]) == nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	prices, err := p.Reader.Prices(ctx, r.Ids)
	if errors.Is(err, application.ErrBatchSize) {
		return nil, status.Error(codes.InvalidArgument, "expected 1..1000 ids")
	}
	if errors.Is(err, application.ErrInvalid) {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	if err != nil {
		return nil, status.Error(codes.Unavailable, "price lookup failed")
	}
	out := &pb.BatchResponse{}
	for _, v := range prices {
		out.Prices = append(out.Prices, &pb.Price{Id: v.ID, Amount: v.Amount.StringFixed(2), Revision: v.Revision})
	}
	return out, nil
}
