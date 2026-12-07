package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/order-service/internal/handler"
	"example.com/order-service/internal/order"
	"example.com/order-service/internal/repository/postgres"
	"example.com/order-service/internal/service"
	"example.com/order-service/internal/transition"
	"example.com/order-service/migrations"
	statuspb "example.com/order-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func database(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	admin, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("orders_test_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer admin.Close()
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" {
		t.Fatal("TEST_DATABASE_URL must be a PostgreSQL URL", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := postgres.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestPostgres(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db := database(t, ctx)
	for _, direction := range []string{"up", "up", "down", "down", "up"} {
		if err := migrations.Apply(ctx, db, direction); err != nil {
			t.Fatal(direction, err)
		}
	}
	repo := postgres.New(db)
	svc := service.NewOrderService(repo)
	input := order.CreateOrderInput{Items: []order.Item{{Name: "A", Quantity: 2, Price: 10}, {Name: "B", Quantity: 1, Price: 5}}}
	value, err := svc.Create(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if value.TotalPrice != 25 || len(value.History) != 1 || !value.History[0].ChangedAt.Equal(value.CreatedAt) {
		t.Fatalf("wrong order: %+v", value)
	}
	list, err := service.NewOrderService(postgres.New(db)).List(ctx)
	if err != nil || len(list) != 1 || len(list[0].Items) != 2 {
		t.Fatalf("persistence: %+v %v", list, err)
	}
	if _, err = svc.GetByID(ctx, 999999); !errors.Is(err, order.ErrOrderNotFound) {
		t.Fatal(err)
	}
	bad := value
	bad.Items = append(append([]order.Item(nil), value.Items...), order.Item{Name: "invalid", Quantity: 0, Price: 1})
	if _, err = repo.Create(ctx, bad); err == nil {
		t.Fatal("bad item accepted")
	}
	var count int
	for table, want := range map[string]int{"orders": 1, "order_items": 2, "order_status_history": 1} {
		if err = db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != want {
			t.Fatalf("rollback %s: %d %v", table, count, err)
		}
	}
	if _, err = svc.UpdateStatus(ctx, value.ID, order.StatusProcessing); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `ALTER TABLE order_status_history ADD CHECK(status <> 'completed')`); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.UpdateStatus(ctx, value.ID, order.StatusCompleted); err == nil {
		t.Fatal("expected history insert failure")
	}
	got, err := svc.GetByID(ctx, value.ID)
	if err != nil || got.Status != order.StatusProcessing || len(got.History) != 2 {
		t.Fatalf("status rollback: %+v %v", got, err)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if _, err = repo.List(cancelled); err == nil {
		t.Fatal("cancelled query succeeded")
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := service.NewOrderService(repo).UpdateStatus(ctx, value.ID, order.StatusCancelled)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		} else if !errors.Is(err, order.ErrInvalidStatusTransition) {
			t.Fatal(err)
		}
	}
	got, err = svc.GetByID(ctx, value.ID)
	if err != nil || successes != 1 || got.Status != order.StatusCancelled || len(got.History) != 3 {
		t.Fatalf("concurrency: %+v %v %d", got, err, successes)
	}
	for i := 1; i < len(got.History); i++ {
		if got.History[i].ChangedAt.Before(got.History[i-1].ChangedAt) {
			t.Fatal("unordered history")
		}
	}
}

func TestHTTPPostgresGRPC(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db := database(t, ctx)
	if err := migrations.Apply(ctx, db, "up"); err != nil {
		t.Fatal(err)
	}
	listener := bufconn.Listen(1 << 20)
	rpc := grpc.NewServer()
	statuspb.RegisterStatusServiceServer(rpc, transition.Server{})
	go rpc.Serve(listener)
	defer rpc.Stop()
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	auth, err := handler.NewAuth(strings.Repeat("x", 32), "write-test", "read-test")
	if err != nil {
		t.Fatal(err)
	}
	router := handler.NewRouterWithAuth(service.NewOrderService(postgres.New(db)).WithChecker(transition.Checker(statuspb.NewStatusServiceClient(conn))), slog.New(slog.NewJSONHandler(io.Discard, nil)), auth)
	call := func(method, path, body, token string, want int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Request-ID", "integration")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != want || res.Header().Get("X-Request-ID") != "integration" {
			t.Fatalf("%s %s: %d %s", method, path, res.Code, res.Body.String())
		}
		return res.Body.Bytes()
	}
	call("GET", "/health", "", "", 200)
	call("GET", "/api/v1/orders", "", "", 401)
	token := func(user, password string) string {
		var res struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.Unmarshal(call("POST", "/api/v1/auth/token", `{"username":"`+user+`","password":"`+password+`"}`, "", 200), &res); err != nil || res.AccessToken == "" {
			t.Fatal(err)
		}
		return res.AccessToken
	}
	writer, reader := token("writer", "write-test"), token("reader", "read-test")
	body := `{"items":[{"name":"A","quantity":2,"price":10}]}`
	call("POST", "/api/v1/orders", body, reader, 403)
	var value order.Order
	if err := json.Unmarshal(call("POST", "/api/v1/orders", body, writer, 201), &value); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/v1/orders/%d", value.ID)
	call("GET", "/api/v1/orders", "", reader, 200)
	call("GET", path, "", reader, 200)
	call("PATCH", path+"/status", `{"status":"completed"}`, writer, 409)
	call("PATCH", path+"/status", `{"status":"processing"}`, writer, 200)
	call("PATCH", path+"/status", `{"status":"completed"}`, writer, 200)
	call("PATCH", path+"/status", `{"status":"cancelled"}`, writer, 409)
	var history []order.StatusChange
	if err := json.Unmarshal(call("GET", path+"/history", "", reader, 200), &history); err != nil || len(history) != 3 {
		t.Fatalf("history: %+v %v", history, err)
	}
	rpc.Stop()
	var second order.Order
	if err := json.Unmarshal(call("POST", "/api/v1/orders", body, writer, 201), &second); err != nil {
		t.Fatal(err)
	}
	secondPath := fmt.Sprintf("/api/v1/orders/%d", second.ID)
	call("PATCH", secondPath+"/status", `{"status":"processing"}`, writer, 500)
	stored, err := postgres.New(db).GetByID(ctx, second.ID)
	if err != nil || stored.Status != order.StatusNew || len(stored.History) != 1 {
		t.Fatalf("RPC failure saved changes: %+v %v", stored, err)
	}
}
