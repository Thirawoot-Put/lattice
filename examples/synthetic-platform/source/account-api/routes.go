package accountapi

import "github.com/go-chi/chi/v5"

func RegisterRoutes(router chi.Router) {
 router.Get("/accounts", listAccounts)
}
func listAccounts() {}
