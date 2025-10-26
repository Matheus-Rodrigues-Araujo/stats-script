package repository

import (
	"context"

	core "example.com/aureonpay/chan/domain/core"
)

// StatsRepository define a abstração para persistir linhas na tabela de estatísticas.
type StatsRepository interface {
	Insert(ctx context.Context, row core.EquipmentStatsTable) error
}
