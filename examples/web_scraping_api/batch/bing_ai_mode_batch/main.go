package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/decodo/sdk-go"
)

func main() {
	client := decodo.NewClient(decodo.Config{
		WebScrapingAPI: &decodo.WebScrapingAPIConfig{APIKey: os.Getenv("DECODO_API_KEY")},
	})
	params := decodo.NewBingAiModeBatchParams()
	params.Prompt = []string{"What is the capital of Lithuania?", "Who wrote Dune?"}
	params.Parse = decodo.Ptr(true)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	batch, err := client.WebScrapingAPI.ScrapeBatch(ctx, params)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if len(batch.Queries) == 0 {
		fmt.Fprintln(os.Stderr, "No queries in batch response")
		os.Exit(1)
	}

	for _, task := range batch.Queries {
		fmt.Printf("Waiting for task %s...\n", task.ID)

		status := decodo.TaskStatus(task.Status)
		for status == decodo.TaskStatusPending {
			select {
			case <-ctx.Done():
				fmt.Fprintln(os.Stderr, "Timed out waiting for results")
				os.Exit(1)
			case <-time.After(3 * time.Second):
			}

			meta, err := client.WebScrapingAPI.GetStatus(ctx, task.ID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting status: %v\n", err)
				os.Exit(1)
			}
			status = meta.Status
		}
		if status != decodo.TaskStatusDone {
			fmt.Fprintf(os.Stderr, "Task %s ended with status %s\n", task.ID, status)
			continue
		}

		results, err := client.WebScrapingAPI.GetResults(ctx, task.ID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting results: %v\n", err)
			os.Exit(1)
		}
		if results == nil || len(results.Results) == 0 {
			fmt.Fprintf(os.Stderr, "No results for task %s\n", task.ID)
			continue
		}
		out, err := json.MarshalIndent(results.Results[0].Content, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error marshaling results: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(out))
	}
}
