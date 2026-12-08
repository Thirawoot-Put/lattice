package accountapi

import "github.com/go-chi/chi/v5"

func RegisterRoutes(router chi.Router) {
	router.Get("/accounts", listAccounts)
}
func listAccounts() { loadAccount() }
func loadAccount()  {}

type Account interface{ ID() string }
type AccountRecord struct{ AccountID string }
