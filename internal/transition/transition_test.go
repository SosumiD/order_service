package transition

import (
	"context"
	"net"
	"testing"
	"time"

	"example.com/order-service/internal/order"
	statuspb "example.com/order-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestRPC(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	statuspb.RegisterStatusServiceServer(server, Server{})
	go server.Serve(listener)
	defer server.Stop()
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	check := Checker(statuspb.NewStatusServiceClient(conn))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	statuses := []order.Status{order.StatusNew, order.StatusProcessing, order.StatusCompleted, order.StatusCancelled, "unknown"}
	for _, from := range statuses {
		for _, to := range statuses {
			actual, err := check(ctx, from, to)
			if err != nil || actual != order.CanTransition(from, to) {
				t.Fatalf("%s -> %s: %v %v", from, to, actual, err)
			}
		}
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if _, err = check(cancelled, order.StatusNew, order.StatusProcessing); err == nil {
		t.Fatal("cancelled call succeeded")
	}
}
