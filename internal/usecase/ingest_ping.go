package usecase

import (
	"context"
	"log"
	"time"

	"github.com/bereke1t2/addis-stream/internal/domain"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type TaxiUseCase struct {
	repo domain.TaxiRepository
	pings chan *domain.TaxiPing
}


var (

	pingProcessed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "addis_stream_pings_total",
		Help: "The total number of successfully processed taxi pings",
	})
)
func NewTaxiUseCase(repo domain.TaxiRepository) *TaxiUseCase {
	uc := &TaxiUseCase{
		repo: repo,
		pings: make(chan *domain.TaxiPing, 3), // Buffered channel to handle incoming pings
	}
	for i := 0; i < 2; i++ { // Start multiple workers to process pings concurrently
		go uc.processPings()
	}

	return uc
}
func (uc *TaxiUseCase) Ingest(ctx context.Context, ping *domain.TaxiPing) error {
    if ping.ID == "" {
        return domain.ErrInvalidTaxiPing
    }
    // Change "CHEF" to "WAITER" here so you don't get confused
    log.Printf("[WAITER] Received ID: %s. Sending to workers...", ping.ID)
    
    uc.pings <- ping 
    return nil
}

func (uc *TaxiUseCase) processPings() {
	for ping := range uc.pings {
		// The worker picks it up and SLEEPS
		time.Sleep(5* time.Second) 
		
		log.Printf("[WORKER] Finished ID: %s at %s", ping.ID, time.Now().Format("15:04:05"))
		
		err := uc.repo.Store(context.Background(), ping)
		pingProcessed.Inc()
		if err != nil {
			log.Printf("[ERROR] Failed to save to Postgres: %v", err)
		} else {
			log.Printf("[SUCCESS] Saved ID: %s to Database", ping.ID)
		}
	}
}