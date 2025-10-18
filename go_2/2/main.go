package main

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

func ExtractLog(inputFileName string, start, end time.Time) ([]string, error) {
	result := []string{}
	f, err := os.Open(inputFileName)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		text := scanner.Text()
		output := strings.Split(text, " ")
		parsedDate := strings.Split(output[0], ".")
		day, err := strconv.Atoi(parsedDate[0])
		if err != nil {
			return nil, err
		}
		m, err := strconv.Atoi(parsedDate[1])
		if err != nil {
			return nil, err
		}
		month := time.Month(m)
		year, err := strconv.Atoi(parsedDate[2])
		if err != nil {
			return nil, err
		}
		date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

		if date.After(start) && date.Before(end) || date == start || date == end {
			result = append(result, text)
		}
	}
	if len(result) == 0 {
		return []string{}, errors.New("empty result")
	}
	return result, nil
}
