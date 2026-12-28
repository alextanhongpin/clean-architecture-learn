// Package controller is the HTTP presentation layer. It parses and validates
// requests, calls a use case and maps the result, or error, to a response.
package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

const (
	maxBodyBytes = 1 << 20

	defaultPageLimit = 50
	maxPageLimit     = 100

	// Limits for POST /confirmation-mails, because it can send mail to anyone.
	mailsPerAddress       = 1
	mailInterval          = time.Minute
	mailRequestsPerClient = 10
	mailRequestInterval   = 6 * time.Second

	readyTimeout = 2 * time.Second
)

// Accounts is what the handlers need from the use case layer.
type Accounts interface {
	Register(ctx context.Context, name string, email accounts.Email) (accounts.UserID, error)
	RequestConfirmation(context.Context, accounts.Email) error
	ConfirmEmail(context.Context, accounts.Token) error
	ListUsers(ctx context.Context, after accounts.UserID, limit int) (accountsuc.UserPage, error)
}

// New returns the API's routes:
//
//	POST /users               register a user
//	GET  /users               list users in pages (?limit=, ?cursor=)
//	POST /confirmation-mails  ask for a new confirmation mail
//	POST /confirmations       confirm an email
//	GET  /livez               200 while the process runs
//	GET  /readyz              200 if it can serve requests, or 503
//
// ready returns an error when something that every request needs is unavailable.
func New(accounts Accounts, ready func(context.Context) error, logger *slog.Logger) http.Handler {
	h := &handler{accounts: accounts, logger: logger, addresses: newLimiter(mailsPerAddress, mailInterval)}
	clients := newLimiter(mailRequestsPerClient, mailRequestInterval)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", handle(h, http.StatusCreated, h.register))
	mux.HandleFunc("GET /users", h.listUsers)
	mux.HandleFunc("POST /confirmation-mails", h.limitClients(clients, handle(h, http.StatusAccepted, h.requestConfirmation)))
	mux.HandleFunc("POST /confirmations", handle(h, http.StatusOK, h.confirmEmail))
	mux.HandleFunc("GET /livez", h.live)
	mux.HandleFunc("GET /readyz", h.ready(ready))
	return mux
}

type handler struct {
	accounts  Accounts
	logger    *slog.Logger
	addresses *limiter // Addresses that a confirmation mail was asked for.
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

type confirmationMailRequest struct {
	Email string `json:"email"`
}

func (r confirmationMailRequest) validate() problems {
	if r.Email == "" {
		return problems{"email": "required"}
	}
	return nil
}

type confirmationMailResponse struct {
	Message string `json:"message"`
}

// requestConfirmation gives the same answer for every well-formed address, so that
// it does not reveal which ones are registered. For the same reason, the limit counts
// every address, before the use case looks for a user.
func (h *handler) requestConfirmation(ctx context.Context, r confirmationMailRequest) (confirmationMailResponse, error) {
	email := accounts.Email(r.Email)
	if err := email.Validate(); err != nil { // Keeps junk out of the limiter.
		return confirmationMailResponse{}, err
	}
	// Most mail systems ignore case, so Ann@ and ann@ are one inbox.
	if err := h.addresses.take(strings.ToLower(r.Email)); err != nil {
		return confirmationMailResponse{}, err
	}
	err := h.accounts.RequestConfirmation(ctx, email)
	switch {
	case errors.Is(err, accounts.ErrUserNotFound),
		errors.Is(err, accounts.ErrAlreadyConfirmed),
		errors.Is(err, accounts.ErrTokenStillValid):
	case err != nil:
		return confirmationMailResponse{}, err
	}
	return confirmationMailResponse{Message: "if this address needs a new confirmation mail, it is on its way"}, nil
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

type listUsersResponse struct {
	Users []userResponse `json:"users"`
	Next  string         `json:"next"` // Empty on the last page.
}

func (h *handler) listUsers(w http.ResponseWriter, r *http.Request) {
	// URL.Query would drop a pair it cannot decode, and a client with a damaged
	// cursor would get the first page again.
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		h.respond(w, r, http.StatusBadRequest, errorResponse{Error: "malformed query string"})
		return
	}
	after, limit, p := parsePage(query)
	if len(p) > 0 {
		h.respond(w, r, http.StatusBadRequest, errorResponse{Error: "invalid request", Fields: p})
		return
	}
	page, err := h.accounts.ListUsers(r.Context(), after, limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	users := []userResponse{} // Encodes as [] rather than null.
	for _, user := range page.Users {
		users = append(users, userResponse{ID: string(user.ID), Name: user.Name, Confirmed: user.Confirmed})
	}
	h.respond(w, r, http.StatusOK, listUsersResponse{Users: users, Next: string(page.Next)})
}

// parsePage reads the cursor and limit parameters. An empty parameter counts as
// a missing one.
func parsePage(query url.Values) (after accounts.UserID, limit int, p problems) {
	p = make(problems)
	limit = defaultPageLimit
	if s := query.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > maxPageLimit {
			p["limit"] = "must be a whole number from 1 to " + strconv.Itoa(maxPageLimit)
		}
		limit = n
	}
	cursor := query.Get("cursor")
	if strings.ContainsFunc(cursor, notAlphanumeric) {
		p["cursor"] = "must contain only ASCII letters and digits"
	}
	return accounts.UserID(cursor), limit, p
}

func notAlphanumeric(r rune) bool {
	return (r < '0' || r > '9') && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z')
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

// fail maps a domain error kind, or a tooManyRequests, to a status. Unknown errors
// are logged and hidden from the client.
func (h *handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var status int
	var tooMany tooManyRequests
	switch {
	case errors.As(err, &tooMany):
		w.Header().Set("Retry-After", strconv.Itoa(tooMany.seconds()))
		status = http.StatusTooManyRequests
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
