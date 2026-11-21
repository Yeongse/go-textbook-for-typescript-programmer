// Package httpapi は、ledger.Service をHTTPで公開する。
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"example.com/ledger/internal/ledger"
)

type server struct {
	svc *ledger.Service
	log *slog.Logger
}

func New(svc *ledger.Service, log *slog.Logger) http.Handler {
	s := &server{svc: svc, log: log}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", s.createAccount)
	mux.HandleFunc("GET /accounts/{id}", s.getAccount)
	mux.HandleFunc("GET /accounts/{id}/entries", s.listEntries)
	mux.HandleFunc("POST /deposits", s.deposit)
	mux.HandleFunc("POST /transfers", s.transfer)
	return mux
}

func (s *server) createAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if !decode(w, r, &req) {
		return
	}
	a, err := s.svc.CreateAccount(r.Context(), req.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *server) getAccount(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.Account(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *server) listEntries(w http.ResponseWriter, r *http.Request) {
	entries, err := s.svc.Entries(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (s *server) deposit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Account string `json:"account"`
		Amount  int64  `json:"amount"`
	}
	if !decode(w, r, &req) {
		return
	}
	t, err := s.svc.Deposit(r.Context(), r.Header.Get("Idempotency-Key"), req.Account, req.Amount)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *server) transfer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		From   string `json:"from"`
		To     string `json:"to"`
		Amount int64  `json:"amount"`
	}
	if !decode(w, r, &req) {
		return
	}
	t, err := s.svc.Transfer(r.Context(), r.Header.Get("Idempotency-Key"), req.From, req.To, req.Amount)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// fail は、エラーの種類を、状態コードとエラーコードに対応させる。
func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ledger.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ledger.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, "account_not_found", "account not found")
	case errors.Is(err, ledger.ErrAccountExists):
		writeError(w, http.StatusConflict, "account_exists", "account already exists")
	case errors.Is(err, ledger.ErrKeyReused):
		writeError(w, http.StatusConflict, "idempotency_key_reused", "idempotency key was used for a different request")
	case errors.Is(err, ledger.ErrInsufficient):
		writeError(w, http.StatusUnprocessableEntity, "insufficient_funds", "insufficient funds")
	default:
		// 想定していないエラー。詳細はログに残し、外には出さない
		s.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body is not valid JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}
