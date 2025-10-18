package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	const n = 5
	queue := make([]string, n)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		switch strings.ToLower(line) {
		case "очередь":
			printQueue(queue)
			continue
		case "количество":
			printCount(queue)
			continue
		case "конец":
			printQueue(queue)
			return
		}

		parts := strings.Fields(line)
		if len(parts) != 2 {
			fmt.Println("Запись на место номер неизвестно невозможна: некорректный ввод")
			continue
		}

		name := parts[0]
		posStr := parts[1]

		pos, err := strconv.Atoi(posStr)
		if err != nil || pos < 1 || pos > n {
			fmt.Printf("Запись на место номер %s невозможна: некорректный ввод\n", posStr)
			continue
		}

		full := true
		for _, v := range queue {
			if v == "" {
				full = false
				break
			}
		}
		if full {
			fmt.Printf("Запись на место номер %d невозможна: очередь переполнена\n", pos)
			continue
		}

		if queue[pos-1] != "" {
			fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", pos)
			continue
		}

		queue[pos-1] = name
	}
}

func printQueue(queue []string) {
	for i, v := range queue {
		if v == "" {
			fmt.Printf("%d. -\n", i+1)
		} else {
			fmt.Printf("%d. %s\n", i+1, v)
		}
	}
}

func printCount(queue []string) {
	occupied := 0
	for _, v := range queue {
		if v != "" {
			occupied++
		}
	}
	free := len(queue) - occupied
	fmt.Printf("Осталось свободных мест: %d\n", free)
	fmt.Printf("Всего человек в очереди: %d\n", occupied)
}
