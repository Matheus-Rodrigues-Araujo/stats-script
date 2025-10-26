package persistency

import (
	"context"
	"fmt"
	"time"

	core "example.com/aureonpay/chan/domain/core"
	repo "example.com/aureonpay/chan/infrastructure/repository"
)

// compile-time assertion that FakeStatsRepo implements the interface
var _ repo.StatsRepository = (*FakeStatsRepo)(nil)

// FakeStatsRepo é uma implementação em memória/simulação da persistência.
type FakeStatsRepo struct{}

func NewFakeStatsRepo() *FakeStatsRepo { return &FakeStatsRepo{} }

// Insert simula escrita na tabela de estatísticas. Retorna erro em casos simulados
// (por exemplo quando ModelID é divisível por 5) para permitir teste de tratamento.
func (f *FakeStatsRepo) Insert(ctx context.Context, row core.EquipmentStatsTable) error {
	// Respeita o contexto
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Simula erro para alguns ModelID (apenas para demonstração)
	if row.ModelID%5 == 0 {
		return fmt.Errorf("simulated persistency error for model_id=%d", row.ModelID)
	}

	fmt.Printf("[PERSIST] inserting id=%s name=%s model_id=%d data_ref=%s\n",
		row.ID, row.Name, row.ModelID, row.DataReferencia.Format(time.RFC3339))

	// Simula custo de escrita
	time.Sleep(700 * time.Millisecond)
	return nil
}
