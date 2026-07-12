package booking

import (
	"sync"
	"sync/atomic"
	"testing"

	"concurrent-seat-booking-system/internal/adapters/redis"

	"github.com/google/uuid"
)

func TestConcurrentService_ExactlyOneWins(t *testing.T) {
	store := NewRedisStore(redis.NewClient("localhost:6379"))
	svc := NewService(store)
	const NumGoRoutines = 100_000

	var (
		success atomic.Int64
		failures atomic.Int64
		wg sync.WaitGroup
	)

	wg.Add(NumGoRoutines)
	for i := range NumGoRoutines {
		go func(userNum int) {
			defer wg.Done()
			_, err := svc.Book(Booking{
				MovieID: "Screen-1",
				SeatID: "1A",
				UserID: uuid.New().String(),
			})

			if(err == nil) {
				success.Add(1)
			} else {
				failures.Add(1)
			}
		}(i)
	}
	
	wg.Wait()

	if got := success.Load(); got != 1{
		t.Errorf("Expected 1 success got %d", got)
	}

	if got := failures.Load(); got != NumGoRoutines-1 {
		t.Errorf("Expected %d, got %d failures", NumGoRoutines-1, got)
	}
}