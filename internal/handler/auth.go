package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Auth struct {
	secret         []byte
	writerPassword string
	readerPassword string
}

type claims struct {
	Subject string `json:"sub"`
	Role    string `json:"role"`
	Expires int64  `json:"exp"`
}

const jwtHeader = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"

func NewAuth(secret, writerPassword, readerPassword string) (*Auth, error) {
	if len(secret) < 32 || writerPassword == "" || readerPassword == "" || writerPassword == readerPassword {
		return nil, errors.New("JWT_SECRET (32+ bytes) and two distinct passwords are required")
	}
	return &Auth{secret: []byte(secret), writerPassword: writerPassword, readerPassword: readerPassword}, nil
}

func (a *Auth) sign(data string) []byte {
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func (a *Auth) issue(user, role string, expiry time.Time) string {
	data, _ := json.Marshal(claims{Subject: user, Role: role, Expires: expiry.Unix()})
	payload := jwtHeader + "." + base64.RawURLEncoding.EncodeToString(data)
	return payload + "." + base64.RawURLEncoding.EncodeToString(a.sign(payload))
}

func (a *Auth) verify(token string) (claims, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != jwtHeader {
		return claims{}, false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, a.sign(parts[0]+"."+parts[1])) {
		return claims{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims{}, false
	}
	var c claims
	if json.Unmarshal(payload, &c) != nil || c.Expires <= time.Now().Unix() {
		return claims{}, false
	}
	if (c.Subject != "writer" || c.Role != "writer") && (c.Subject != "reader" || c.Role != "reader") {
		return claims{}, false
	}
	return c, true
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="orders"`)
	writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid or missing credentials", Code: "UNAUTHORIZED"})
}

func (a *Auth) token(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	var password string
	switch input.Username {
	case "writer":
		password = a.writerPassword
	case "reader":
		password = a.readerPassword
	default:
		unauthorized(w)
		return
	}
	if !hmac.Equal([]byte(input.Password), []byte(password)) {
		unauthorized(w)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"access_token": a.issue(input.Username, input.Username, time.Now().Add(time.Hour)), "token_type": "Bearer", "expires_in": 3600})
}

func (a *Auth) protect(next http.HandlerFunc, write bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			unauthorized(w)
			return
		}
		c, ok := a.verify(token)
		if !ok {
			unauthorized(w)
			return
		}
		if write && c.Role != "writer" {
			writeJSON(w, http.StatusForbidden, errorResponse{Error: "insufficient permissions", Code: "FORBIDDEN"})
			return
		}
		next(w, r)
	}
}
