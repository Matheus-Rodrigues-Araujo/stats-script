package application

import (
	"context"
	"fmt"
	"time"

	core "example.com/aureonpay/chan/domain/core"
	repo "example.com/aureonpay/chan/infrastructure/repository"
)

// ValidateJob valida se o job contém dados aceitáveis.
func ValidateJob(j core.Job) error {
	if j.ID <= 0 {
		return fmt.Errorf("id inválido: %d", j.ID)
	}
	if j.Source == "" {
		return fmt.Errorf("source vazio")
	}
	return nil
}

// FetchData simula a busca de dados detalhados para o ID informado.
// Retorna uma estrutura que representaria a linha a ser inserida na tabela de estatística.
func FetchData(j core.Job) (core.EquipmentStatsTable, error) {
	// Se o ID for ímpar, simulamos registro não encontrado
	if j.ID%2 == 1 {
		return core.EquipmentStatsTable{}, fmt.Errorf("registro não encontrado para id=%d", j.ID)
	}

	et := core.EquipmentStatsTable{
		ID:             fmt.Sprintf("eq-%d", j.ID),
		Name:           fmt.Sprintf("Equipamento %d (%s)", j.ID, j.Source),
		ModelID:        j.ID % 1000,
		DataReferencia: time.Now(),
	}

	// Simula latência
	time.Sleep(300 * time.Millisecond)
	return et, nil
}

// ProcessJob executa a regra: validar -> buscar -> inserir (via repo). Retorna erro tratado para
// permitir ao caller decidir o que fazer (retry/log/etc).
func ProcessJob(ctx context.Context, repo repo.StatsRepository, tableName string, j core.Job) error {
	// 1) validar
	if err := ValidateJob(j); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// 2) buscar dados
	data, err := FetchData(j)
	if err != nil {
		return fmt.Errorf("fetch failed: %w", err)
	}

	// 3) inserir via repository
	if err := repo.Insert(ctx, data); err != nil {
		return fmt.Errorf("insert failed: %w", err)
	}

	fmt.Printf("[APP] processed job id=%d -> inserted row id=%s\n", j.ID, data.ID)
	return nil
}
