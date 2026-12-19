package mappers

import (
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
)

func MapAccounts(accounts []*domain.Account) ([]models.AccountResponse){
	var accRes []models.AccountResponse
	for _, acc := range accounts {
		accRes = append(accRes, MapAccount(acc))
	}
	
	return accRes
}


func MapAccount(account *domain.Account) models.AccountResponse {
	return models.AccountResponse{
		ID: account.ID,
		ExternalID: account.ExternalID,
		Currency: account.Currency,
		AvailableBalance: account.AvailableBalance.String(),
		Status: account.Status,
		CreatedAt: account.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}