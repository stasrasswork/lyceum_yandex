package main

import (
	"context"
	"sync"
)

type Item struct {
	Id    int
	Value int
}

func ParallelMapCtx(ctx context.Context, inputs []int, fn func(int) int, workers int) ([]int, error) {
	resultsCh := make(chan Item, len(inputs))
	result := make([]int, len(inputs))

	inputsCh := make(chan Item, len(inputs))
	for ind, input := range inputs {
		inputsCh <- Item{ind, input}
	}
	close(inputsCh)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(ctx, inputsCh, resultsCh, fn)
		}()
	}
	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case res, ok := <-resultsCh:
			if !ok {
				return result, nil
			}
			result[res.Id] = res.Value
		}
	}
}

func worker(ctx context.Context, inputCh <-chan Item, resultCh chan<- Item, fn func(int) int) {
	for {
		select {
		case <-ctx.Done():
			return
		case item, ok := <-inputCh:
			if !ok {
				return
			}
			resultCh <- Item{item.Id, fn(item.Value)}
		}
	}
}
func main() {
}
