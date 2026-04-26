package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	// "time"
)

const (
	totalRequests = 5_000
	concurrency   = 100
	url           = "https://jubilant-trout-ggpqjxqqwjj2pgx6-8080.app.github.dev/"
)

type Payload struct {
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func worker(jobs <-chan int, wg *sync.WaitGroup, client *http.Client) {
	defer wg.Done()

	for i := range jobs {
		payload := Payload{
			Title:     fmt.Sprintf("Estudar Go %d", i),
			Completed: i%2 == 0,
		}

		body, err := json.Marshal(payload)
		if err != nil {
			fmt.Println("erro ao serializar:", err)
			continue
		}

		req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
		if err != nil {
			fmt.Println("erro ao criar request:", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("erro na request:", err)
			continue
		}

		resp.Body.Close()
	}
}

func main() {
	// start := time.Now()

	// jobs := make(chan int, totalRequests)
	// wg := sync.WaitGroup{}

	// client := &http.Client{
	// 	Timeout: 5 * time.Second,
	// }

	// // cria workers
	// for w := 0; w < concurrency; w++ {
	// 	wg.Add(1)
	// 	go worker(jobs, &wg, client)
	// }

	// // envia jobs
	// for i := 1; i <= totalRequests; i++ {
	// 	jobs <- i
	// }
	// close(jobs)

	// wg.Wait()

	// fmt.Println("Finalizado em:", time.Since(start))

	s := [5]int{1, 2, 3, 4, 5}
	s[4] = 6 // isso vai causar um panic: index out of range
	fmt.Printf("%v - %d - %d\n", s, len(s), cap(s))

	d := []int{}
	d[0] = 6 // isso é válido, pois slices são dinâmicos
	fmt.Printf("%v - %d - %d\n", d, len(d), cap(d))
}
