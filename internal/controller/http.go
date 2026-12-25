// Package controller is the HTTP presentation layer. It parses and validates
// requests, calls a use case and maps the result, or error, to a response.
package controller

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"log/slog"
	"net/http"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

const maxBodyBytes = 1 << 20

// Accounts is what the handlers need from the use case layer.
type Accounts interface {
	Register(ctx context.Context, name string, email accounts.Email) (accounts.UserID, error)
	ConfirmEmail(context.Context, accounts.Token) error
	ListUsers(context.Context) iter.Seq2[accountsuc.UserView, error]
}

// New returns the API's routes:
//
//	POST /users          register a user
//	GET  /users          list users
//	POST /confirmations  confirm an email
func New(accounts Accounts, logger *slog.Logger) http.Handler {
	h := &handler{accounts: accounts, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", handle(h, http.StatusCreated, h.register))
	mux.HandleFunc("GET /users", h.listUsers)
	mux.HandleFunc("POST /confirmations", handle(h, http.StatusOK, h.confirmEmail))
	return mux
}

type handler struct {
	accounts Accounts
	logger   *slog.Logger
}

type registerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (r registerRequest) validate() problems {
	p := make(problems)
	if r.Name == "" {
		p["name"] = "required"
	}
	if r.Email == "" {
		p["email"] = "required"
	}
	return p
}

type registerResponse struct {
	ID string `json:"id"`
}

func (h *handler) register(ctx context.Context, r registerRequest) (registerResponse, error) {
	id, err := h.accounts.Register(ctx, r.Name, accounts.Email(r.Email))
	return registerResponse{ID: string(id)}, err
}

type confirmRequest struct {
	Token string `json:"token"`
}

func (r confirmRequest) validate() problems {
	if r.Token == "" {
		return problems{"token": "required"}
	}
	return nil
}

type confirmResponse struct {
	Confirmed bool `json:"confirmed"`
}

func (h *handler) confirmEmail(ctx context.Context, r confirmRequest) (confirmResponse, error) {
	if err := h.accounts.ConfirmEmail(ctx, accounts.Token(r.Token)); err != nil {
		return confirmResponse{}, err
	}
	return confirmResponse{Confirmed: true}, nil
}

type userResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Confirmed bool   `json:"confirmed"`
}

func (h *handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users := []userResponse{} // Encodes as [] rather than null.
	for user, err := range h.accounts.ListUsers(r.Context()) {
		if err != nil {
			h.fail(w, r, err)
			return
		}
		users = append(users, userResponse{ID: string(user.ID), Name: user.Name, Confirmed: user.Confirmed})
	}
	h.respond(w, r, http.StatusOK, users)
}

// problems maps a request field to what is wrong with it.
type problems map[string]string

type request interface{ validate() problems }

// handle adapts a typed function to an http.HandlerFunc, so that decoding,
// validation and encoding are written once.
func handle[In request, Out any](h *handler, status int, fn func(context.Context, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in In
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&in); err != nil {
			h.respond(w, r, http.StatusBadRequest, errorResponse{Error: "malformed JSON body"})
			return
		}
		if p := in.validate(); len(p) > 0 {
			h.respond(w, r, http.StatusBadRequest, errorResponse{Error: "invalid request", Fields: p})
			return
		}
		out, err := fn(r.Context(), in)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		h.respond(w, r, status, out)
	}
}

type errorResponse struct {
	Error  string   `json:"error"`
	Fields problems `json:"fields,omitempty"`
}

// fail maps a domain error kind to a status. Unknown errors are logged and
// hidden from the client.
func (h *handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var status int
	switch {
	case errors.Is(err, domain.ErrInvalid):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, domain.ErrExpired):
		status = http.StatusGone
	default:
		h.logger.ErrorContext(r.Context(), "request failed", "route", r.Pattern, "error", err)
		h.respond(w, r, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}
	h.respond(w, r, status, errorResponse{Error: err.Error()})
}

func (h *handler) respond(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response", "route", r.Pattern, "error", err)
	}
}
