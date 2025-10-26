package core

import "time"

// EquipmentStatsTable representa a tabela de estatística onde diferentes equipamentos
// (ONU, STB, CPE...) serão persistidos com o mesmo formato.
type EquipmentStatsTable struct {
	ID             string
	Name           string
	ModelID        int64
	DataReferencia time.Time
}

// Job representa um trabalho a ser processado — a fonte identifica o tipo/serviço.
type Job struct {
	ID     int64
	Source string
}

// Modelos dos diferentes equipamentos (simples placeholders — podem ser expandidos).
type ONU struct {
	Serial string
	Model  int64
}

type STB struct {
	Serial string
	Model  int64
}

type CPE struct {
	Serial string
	Model  int64
}
