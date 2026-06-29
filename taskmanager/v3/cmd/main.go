package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// requests := make(chan int, 200)

	// for i := 1; i <= 200; i++ {
	// 	requests <- i
	// }

	// close(requests)

	// limiter := time.Tick(200 * time.Millisecond)

	// for req := range requests {
	// 	<-limiter
	// 	fmt.Println("request", req, time.Now())
	// }

	// burstyLimiter := make(chan time.Time, 3)

	// for range 3 {
	// 	burstyLimiter <- time.Now()
	// }

	// go func() {
	// 	for t := range time.Tick(200 * time.Millisecond) {
	// 		burstyLimiter <- t
	// 	}
	// }()

	// burstyRequests := make(chan int, 5)

	// for i := 1; i <= 5; i++ {
	// 	burstyRequests <- i
	// }

	// close(burstyRequests)
	// for req := range burstyRequests {
	// 	<-burstyLimiter
	// 	fmt.Println("request", req, time.Now())
	// }

	var ops atomic.Uint64

	var wg sync.WaitGroup

	for range 50 {
		wg.Go(
			func() {
				for range 1000 {
					fmt.Println("ops:", ops.Load())
					ops.Add(1)
					fmt.Println("======")
				}
			},
		)
	}

	wg.Wait()

	fmt.Println("ops:", ops.Load())

}
