package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

type Ticket struct {
	Ticket string
	User   string
	Status string
	Date   time.Time
}

func GetTasks(ctx context.Context, r io.Reader, w io.Writer, user *string, status *string, timeout time.Duration) error {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	scanner := bufio.NewScanner(r)
	first := true

	if _, err := w.Write([]byte{'['}); err != nil {
		return err
	}

	validStatuses := map[string]bool{
		"Готово":           true,
		"В работе":         true,
		"Не будет сделано": true,
	}

	var ticket Ticket
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return fmt.Errorf("operation canceled: %w", ctx.Err())
		default:
		}

		parts := strings.Split(scanner.Text(), "_")
		if len(parts) != 4 {
			continue
		}

		ticketID := parts[0]
		ticketUser := parts[1]
		ticketStatus := parts[2]

		if !validStatuses[ticketStatus] {
			continue
		}

		ticketDate, err := time.Parse("2006-01-02", parts[3])
		if err != nil {
			continue
		}

		if user != nil && ticketUser != *user {
			continue
		}
		if status != nil && ticketStatus != *status {
			continue
		}

		ticket = Ticket{ticketID, ticketUser, ticketStatus, ticketDate}

		if !first {
			w.Write([]byte{','})
		} else {
			first = false
		}

		data, err := json.Marshal(ticket)
		if err != nil {
			return err
		}
		if _, err = w.Write(data); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	if _, err := w.Write([]byte{']'}); err != nil {
		return err
	}

	return nil
}
