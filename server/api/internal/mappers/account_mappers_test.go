package mappers

import (
	"encoding/json"
	"testing"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/shopspring/decimal"
)

func TestAccountResponseUsesExternalIDWithoutInternalID(t *testing.T) {
	response := MapAccount(&domain.Account{
		ID:               42,
		ExternalID:       "account-public-ref",
		Currency:         "INR",
		AvailableBalance: decimal.NewFromInt(100),
	})

	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if _, exists := fields["id"]; exists {
		t.Fatal("account response must not expose the internal account ID")
	}
	if _, exists := fields["external_id"]; !exists {
		t.Fatal("account response must include the external account ID")
	}
}

func TestPortfolioResponseOmitsInternalAccountID(t *testing.T) {
	response := MapPortfolio(&domain.Portfolio{
		AccountID:        42,
		Currency:         "INR",
		AvailableBalance: decimal.NewFromInt(100),
		Positions:        []domain.PortfolioPosition{},
	})

	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if _, exists := fields["account_id"]; exists {
		t.Fatal("portfolio response must not expose the internal account ID")
	}
}
