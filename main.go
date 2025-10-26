package main

import (
	"context"
	"fmt"
	"sync"

	app "example.com/aureonpay/chan/application"
	core "example.com/aureonpay/chan/domain/core"
	persist "example.com/aureonpay/chan/infrastructure/persistency"
	repo "example.com/aureonpay/chan/infrastructure/repository"
)

// ExecStatsScript produz jobs (IDs + Source) e envia para o canal.
// Cada produced job incrementa the consumersWG (workers utiliza para esperar completar).
func ExecStatsScript(ch chan<- core.Job, tableName string, modelsID []int64, source string, consumersWG *sync.WaitGroup, producerWG *sync.WaitGroup) {
	defer producerWG.Done()

	fmt.Printf("[PRODUCER %s] iniciando produção para tabela %s\n", source, tableName)

	for _, id := range modelsID {
		consumersWG.Add(1)
		job := core.Job{ID: id, Source: source}
		fmt.Printf("[PRODUCER %s] produzindo id=%d\n", source, id)
		ch <- job
	}
	fmt.Printf("[PRODUCER %s] finalizado\n", source)
	fmt.Println("----------------------------------")
}

// worker consome jobs do canal e chama application.ProcessJob para cada um. Ao terminar um job, decrementa consumersWG.
func worker(workerID int, ch <-chan core.Job, tableName string, rep repo.StatsRepository, consumersWG *sync.WaitGroup, done chan<- struct{}) {
	for job := range ch {
		fmt.Printf("[WORKER %d] recebido id=%d source=%s\n", workerID, job.ID, job.Source)

		// processa via camada de aplicação
		ctx := context.Background()
		if err := app.ProcessJob(ctx, rep, tableName, job); err != nil {
			fmt.Printf("[WORKER %d] PROCESS FAILED id=%d err=%v\n", workerID, job.ID, err)
			consumersWG.Done()
			continue
		}

		consumersWG.Done()
	}
	fmt.Printf("[WORKER %d] encerrando\n", workerID)
	if done != nil {
		done <- struct{}{}
	}
}

func main() {
	const (
		tableName = "equipment_stats"

		onu        = "FTTH ONU"
		cpe        = "FTTH CPE"
		stb        = "IPTV STB"
		numWorkers = 4
	)

	jobs := make(chan core.Job, 20)

	stbData := []int64{123878, 534514, 34345, 123123123, 56342}
	onuData := []int64{12344123, 12314, 34345, 123123123, 566678}
	cpeData := []int64{6661231213, 454514, 345, 4234223123, 562}

	var consumersWG sync.WaitGroup
	var producerWG sync.WaitGroup

	// criar repositório (persistência)
	repository := persist.NewFakeStatsRepo()

	// iniciar pool de workers
	done := make(chan struct{}, numWorkers)
	
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, tableName, repository, &consumersWG, done)
	}

	producerWG.Add(3)
	go ExecStatsScript(jobs, tableName, stbData, stb, &consumersWG, &producerWG)
	go ExecStatsScript(jobs, tableName, onuData, onu, &consumersWG, &producerWG)
	go ExecStatsScript(jobs, tableName, cpeData, cpe, &consumersWG, &producerWG)

	producerWG.Wait()
	close(jobs)

	consumersWG.Wait()

	for i := 0; i < numWorkers; i++ {
		<-done
	}

	fmt.Println("Todas inserções processadas com sucesso")
}
