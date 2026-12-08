package reportworker

import (
	"github.com/go-resty/resty/v2"
	"os"
)

func LoadAccounts() error {
	client := resty.New()
	client.SetBaseURL(os.Getenv("ACCOUNT_API_URL"))
	_, err := client.R().Get("/accounts")
	return err
}
