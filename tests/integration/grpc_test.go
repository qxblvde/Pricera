//go:build e2e

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	pb "github.com/qxblvde/Pricera/api/pricesv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestGRPC(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	resp, err := http.PostForm("http://localhost:8088/realms/pricera/protocol/openid-connect/token", url.Values{"client_id": {"pricera-api"}, "grant_type": {"password"}, "username": {"admin"}, "password": {"admin"}})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var token struct {
		Value string `json:"access_token"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&token); err != nil {
		t.Fatal(err)
	}
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	c := pb.NewPricesClient(conn)
	req := &pb.BatchRequest{Ids: []string{uuid.NewString()}}
	if _, err = c.BatchGet(ctx, req); status.Code(err) != codes.Unauthenticated {
		t.Fatal(err)
	}
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token.Value)
	for range 2 {
		id := uuid.NewString()
		request, _ := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:8080/api/products", strings.NewReader(`{"sku":"`+id+`","name":"grpc","basePrice":100,"minPrice":70}`))
		request.Header.Set("Authorization", "Bearer "+token.Value)
		resp, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		var p struct{ ID string }
		err = json.NewDecoder(resp.Body).Decode(&p)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 201 {
			t.Fatal(err, resp.Status)
		}
		req.Ids = append(req.Ids, p.ID)
	}
	out, err := c.BatchGet(ctx, req)
	if err != nil || len(out.Prices) != 2 || out.Prices[0].Amount != "100.00" {
		t.Fatal(out, err)
	}
}
