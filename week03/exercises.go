package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"batchapp/batch"
)

// B1
func exerciseB1() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Println("hello", n)
		}(i)
	}

	wg.Wait()
}

// B2
func exerciseB2() {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)

	for v := range ch {
		fmt.Print(v, " ")
	}

	v, ok := <-ch
	fmt.Println(v, ok)
}

// B3
func exerciseB3() {
	ch := make(chan string)
	go func() {
		ch <- "ping"
	}()
	fmt.Println(<-ch)

	ch2 := make(chan string, 1)
	ch2 <- "ping"
	fmt.Println(<-ch2)
}

// B4
func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup

	for i, n := range nums {
		wg.Add(1)
		go func(i, n int) {
			defer wg.Done()
			res[i] = n * n
		}(i, n)
	}

	wg.Wait()
	return res
}

// I1
func exerciseI1() {
	jobs := make(chan int, 1)

	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
}

// I3
func concurrentTitles(titles []string) []string {
	var mu sync.Mutex
	var wg sync.WaitGroup
	result := make([]string, 0, len(titles))

	for _, title := range titles {
		wg.Add(1)
		go func(title string) {
			defer wg.Done()
			mu.Lock()
			result = append(result, title)
			mu.Unlock()
		}(title)
	}

	wg.Wait()
	return result
}

// I4
func countByYear(books []batch.Book, workers int) map[int]int {
	jobs := make(chan batch.Book)
	years := make(chan int)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > 2000 {
					years <- b.Year
				}
			}
		}()
	}

	go func() {
		for _, b := range books {
			jobs <- b
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(years)
	}()

	counts := make(map[int]int)
	for year := range years {
		counts[year]++
	}

	return counts
}

// A2
func countWithTimeout(books []batch.Book) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()

	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0

	size := (len(books) + 3) / 4

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))

		wg.Add(1)
		go func(part []batch.Book) {
			defer wg.Done()

			for _, b := range part {
				time.Sleep(time.Millisecond)

				if b.Year > 2000 {
					mu.Lock()
					total++
					mu.Unlock()
				}

				if ctx.Err() != nil {
					return
				}
			}
		}(books[start:end])
	}

	wg.Wait()

	mu.Lock()
	fmt.Println("partial count:", total)
	mu.Unlock()
	fmt.Println("error:", ctx.Err())
	fmt.Println("all workers exited: true")
}

// A3
func benchmarkCounts() {
	books := batch.Generate(1_000_000)

	start := time.Now()
	seq := batch.CountSequential(books, 2000)
	fmt.Println("sequential:", seq, time.Since(start))

	start = time.Now()
	ch, err := batch.CountChannels(context.Background(), books, 2000, 4)
	fmt.Println("channels:", ch, err, time.Since(start))

	start = time.Now()
	mu := batch.CountMutex(books, 2000, 4)
	fmt.Println("mutex:", mu, time.Since(start))
}
