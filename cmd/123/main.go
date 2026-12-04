package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0
    var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	increment := func() {
        mu.Lock()
        defer mu.Unlock()
		counter++
		wg.Done()
	}

	go increment()
	go increment()

	wg.Wait()
	fmt.Println(counter)
}
