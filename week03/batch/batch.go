package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{
			ID:    i + 1,
			Title: fmt.Sprintf("Book %d", i+1),
			Year:  1950 + i%76,
		}
	}
	return books
}

func CountSequential(books []Book, after int) int {
	n := 0
	for _, b := range books {
		if b.Year > after {
			n++
		}
	}
	return n
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	if workers <= 0 {
		return 0, fmt.Errorf("workers must be positive")
	}

	jobs := make(chan Book)
	results := make(chan int)

	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for b := range jobs {
				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)

		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for r := range results {
		total += r
	}

	return total, ctx.Err()
}

func CountMutex(books []Book, after, workers int) int {
	if workers <= 0 || len(books) == 0 {
		return 0
	}

	var mu sync.Mutex
	var total int
	var wg sync.WaitGroup

	size := (len(books) + workers - 1) / workers

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))

		wg.Add(1)
		go func(part []Book) {
			defer wg.Done()

			for _, b := range part {
				if b.Year > after {
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}(books[start:end])
	}

	wg.Wait()
	return total
}

type Counts struct {
	After2000  int
	Before1970 int
}

func CountTwoRanges(ctx context.Context, books []Book, workers int) (Counts, error) {
	if workers <= 0 {
		return Counts{}, fmt.Errorf("workers must be positive")
	}

	jobs := make(chan Book)
	results := make(chan Counts)

	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			local := Counts{}
			for b := range jobs {
				if b.Year > 2000 {
					local.After2000++
				}
				if b.Year < 1970 {
					local.Before1970++
				}
			}

			select {
			case results <- local:
			case <-ctx.Done():
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	var total Counts
	for r := range results {
		total.After2000 += r.After2000
		total.Before1970 += r.Before1970
	}

	return total, ctx.Err()
}

func CountChannelsLocal(ctx context.Context, books []Book, after, workers int) (int, error) {
	if workers <= 0 {
		return 0, fmt.Errorf("workers must be positive")
	}

	jobs := make(chan Book)
	results := make(chan int, workers)

	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			local := 0
			for b := range jobs {
				if b.Year > after {
					local++
				}
			}

			results <- local
		}()
	}

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	total := 0
	for n := range results {
		total += n
	}

	return total, ctx.Err()
}

func FirstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case value, ok := <-ch:
		if !ok {
			return "", fmt.Errorf("channel closed")
		}
		return value, nil
	case <-time.After(d):
		return "", context.DeadlineExceeded
	}
}
