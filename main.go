package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dodit-widihantoro/go-chatbot/pkg/common"
	"github.com/dodit-widihantoro/go-chatbot/pkg/server"
	"github.com/lexlapax/go-llms/pkg/llm/domain"
	"github.com/lexlapax/go-llms/pkg/llm/provider"
)

func main() {

	fmt.Println("== GO-CHATBOT ==")

	cs := common.NewSystemService()
	cs.LoadEnv(".env")

	hs, err := server.NewHttpService(cs)

	fmt.Println(err)

	go func() {
		log.Printf("== CHAT BOT START ==")
		hs.Start()
	}()

	go func() {
		log.Printf("== SSO START ==")
		hs.StartSSO()
	}()

	go func() {
		log.Printf("== CLIENT START ==")
		hs.StartCLIENT()
	}()
	select {}
}

func main_() {
	// Create an Ollama provider
	ollamaProvider := provider.NewOllamaProvider("llama3.2",
		provider.WithOllamaHost("http://localhost:11434"),
		provider.WithOllamaTimeout(2*time.Minute),
	)

	ctx := context.Background()

	// Generate a response
	response, err := ollamaProvider.Generate(ctx, "What is the capital of France?")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Response: %s\n", response)

	// Stream a response
	stream, err := ollamaProvider.Stream(ctx, "Tell me a joke about programming",
		domain.WithTemperature(0.8),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("Streaming: ")
	for token := range stream {
		fmt.Print(token.Text)
	}
	fmt.Println()

}
