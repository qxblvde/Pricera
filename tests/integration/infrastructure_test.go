//go:build integration

package integration

import (
	"context"
	"net"
	"testing"

	"github.com/docker/go-connections/nat"
	testcontainers "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func start(t *testing.T, ctx context.Context, image, port string) string {
	t.Helper()
	req := testcontainers.ContainerRequest{Image: image, ExposedPorts: []string{port}, WaitingFor: wait.ForListeningPort(nat.Port(port))}
	if port == "5432/tcp" {
		req.Env = map[string]string{"POSTGRES_PASSWORD": "test"}
		req.WaitingFor = wait.ForLog("database system is ready to accept connections").WithOccurrence(2)
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	check(t, err)
	t.Cleanup(func() { check(t, c.Terminate(context.Background())) })
	host, err := c.Host(ctx)
	check(t, err)
	mapped, err := c.MappedPort(ctx, nat.Port(port))
	check(t, err)
	return net.JoinHostPort(host, mapped.Port())
}
