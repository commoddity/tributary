package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"
)

func healthProbe(client *http.Client, url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("readyz status %d", resp.StatusCode)
	}
	return nil
}

func runHealthProbe(args []string, stdout, stderr *os.File) int {
	url := "http://127.0.0.1:8080/readyz"
	if len(args) > 0 && len(args[0]) > 0 {
		url = args[0]
	}
	if err := healthProbe(http.DefaultClient, url); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: health: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "ok")
	return 0
}
