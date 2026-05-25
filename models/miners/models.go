package models

import (
	"context"

	"github.com/google/uuid"
)

type MinerInfo struct {
	Id     uuid.UUID `json:"id"`
	Class  MinerType `json:"class"`
	Energy Coal      `json:"energy"`
	Power  Coal      `json:"power"`
}

type (
	Coal      int64
	MinerType string
)

const (
	MinerTypeLittle  MinerType = "Little"
	MinerTypeDefault MinerType = "Default"
	MinerTypeSuper   MinerType = "Super"
)

type Miner interface {
	Run(ctx context.Context) <-chan Coal
	Info() MinerInfo
}
