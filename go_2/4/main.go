package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

type Result struct {
	Name string
	Mark int
	Err  error
}

func Average(names []string) (int, []Result, error) {
	if len(names) == 0 {
		return 0, nil, errors.New("empty names list")
	}

	wg := &sync.WaitGroup{}
	ch := make(chan Result, len(names))

	for _, name := range names {
		name := name
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Get(fmt.Sprintf("http://localhost:8082/mark?name=%s", name))
			if err != nil {
				ch <- Result{"", 0, err}
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusInternalServerError {
				ch <- Result{"", 0, errors.New("server error")}
				return
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				ch <- Result{"", 0, err}
				return
			}

			mark, err := strconv.Atoi(string(body))
			if err != nil {
				ch <- Result{"", 0, err}
				return
			}

			ch <- Result{name, mark, nil}
		}()
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	var results []Result
	sum := 0

	for val := range ch {
		if val.Err != nil {
			return 0, nil, val.Err
		}
		results = append(results, val)
		sum += val.Mark
	}

	if len(results) == 0 {
		return 0, nil, errors.New("no successful responses")
	}

	return sum / len(results), results, nil
}
func CompareList(names []string) (map[string]string, error) {
	avgMark, students, err := Average(names)
	if err != nil {
		return nil, err
	}

	mp := make(map[string]string)

	for _, student := range students {

		switch {
		case student.Mark > avgMark:
			mp[student.Name] = ">"
		case student.Mark < avgMark:
			mp[student.Name] = "<"
		default:
			mp[student.Name] = "="
		}
	}

	return mp, nil
}
