package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/order-service/internal/repository/memory"
	"example.com/order-service/internal/service"
)

func TestAuth(t *testing.T) {
	auth, err := NewAuth(strings.Repeat("a", 32), "writer-test", "reader-test")
	if err != nil {
		t.Fatal(err)
	}
	for _, config := range [][3]string{{"short", "a", "b"}, {strings.Repeat("a", 32), "", "b"}, {strings.Repeat("a", 32), "a", "a"}} {
		if _, err = NewAuth(config[0], config[1], config[2]); err == nil {
			t.Fatal("accepted bad config")
		}
	}
	router := NewRouterWithAuth(service.NewOrderService(memory.NewOrderRepository()), slog.New(slog.NewJSONHandler(io.Discard, nil)), auth)
	login := func(user, password string) string {
		t.Helper()
		res := request(router, "POST", "/api/v1/auth/token", `{"username":"`+user+`","password":"`+password+`"}`)
		expectStatus(t, res, 200)
		var value struct {
			Token string `json:"access_token"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &value); err != nil || value.Token == "" {
			t.Fatal("missing token", err)
		}
		return value.Token
	}
	writer, reader := login("writer", "writer-test"), login("reader", "reader-test")
	for _, tt := range []struct {
		method, path, body, token string
		want                      int
	}{
		{"GET", "/health", "", "", 200},
		{"GET", "/api/v1/orders", "", "", 401},
		{"GET", "/api/v1/orders", "", "Bearer bad", 401},
		{"GET", "/api/v1/orders", "", "Bearer " + auth.issue("writer", "writer", time.Now().Add(-time.Hour)), 401},
		{"GET", "/api/v1/orders", "", "Bearer " + writer + "x", 401},
		{"GET", "/api/v1/orders", "", "Bearer " + reader, 200},
		{"POST", "/api/v1/orders", `{"items":[{"name":"A","quantity":2,"price":3}]}`, "Bearer " + reader, 403},
		{"POST", "/api/v1/orders", `{"items":[{"name":"A","quantity":2,"price":3}]}`, "Bearer " + writer, 201},
		{"PATCH", "/api/v1/orders/1/status", `{"status":"processing"}`, "Bearer " + reader, 403},
		{"PATCH", "/api/v1/orders/1/status", `{"status":"processing"}`, "Bearer " + writer, 200},
		{"GET", "/api/v1/orders/1/history", "", "Bearer " + reader, 200},
		{"POST", "/api/v1/auth/token", `{"username":"writer","password":"bad"}`, "", 401},
		{"POST", "/api/v1/auth/token", `{"username":"unknown","password":"bad"}`, "", 401},
		{"POST", "/api/v1/auth/token", `{`, "", 400},
		{"GET", "/api/v1/auth/token", "", "", 405},
	} {
		t.Run(tt.method+tt.path+tt.token[:min(len(tt.token), 10)], func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Authorization", tt.token)
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			expectStatus(t, res, tt.want)
		})
	}
}
