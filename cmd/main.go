package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"text_parser/internal/parser"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY not set")
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.groq.com/openai/v1"),
	)

	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	items, rawJSON, err := parser.ParseTextWithRetry(ctx, &client, string(inputData), 2)
	if err != nil {
		log.Printf("Warning: failed to parse after retries: %v", err)
		if rawJSON != "" {
			_ = os.WriteFile("output_failed.json", []byte(rawJSON), 0644)
		}
	} else {
		output, _ := json.MarshalIndent(items, "", "  ")
		err = os.WriteFile("output.json", output, 0644)
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Parsing finished successfully")
	}
}
