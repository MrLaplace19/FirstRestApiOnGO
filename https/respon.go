package https


import (
	"companyminers/models/miners"
	"companyminers/models/equiments"
)

type BalanceInfo struct {
	Balance int64 `json:"balance"`
}

type InfoAboutMinersResponse struct {
	Little  int64 `json:"little"`
	Default int64 `json:"default"`
	Super   int64 `json:"super"`
}

type BuyMinerRequest struct {
	Type models.MinerType `json:"type"`
}

type BuyEquipmentRequest struct {
	Type equiments.EquimentType `json:"type"`
}