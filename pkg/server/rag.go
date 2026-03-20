package server

import (
	"context"
	"fmt"
	"os"

	"github.com/astrica1/gollama"
	"github.com/dodit-widihantoro/go-chatbot/pkg/common"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type RAGSystem struct {
	client *gollama.Client
	common *common.SystemService
}

func NewRAGService(common_ *common.SystemService) (*RAGSystem, error) {

	return &RAGSystem{
		common: common_,
	}, nil
}

func (rs *RAGSystem) Start() error {

	e := echo.New()
	e.Static("/js", "public/js")
	e.Static("/css", "public/css")
	e.Use(middleware.RequestLogger())

	e.GET("/", func(c *echo.Context) error {
		//return c.String(http.StatusOK, "Hello, World!")
		return c.File("public/index.html")
	})

	if err := e.Start(":" + os.Getenv("WEB_SERVER_PORT")); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	} else {
		e.Logger.Info("Server Started using port "+os.Getenv("WEB_SERVER_PORT"), "info", err)
	}

	return nil
}

func (rs *RAGSystem) Query(ctx context.Context, question string, documents []string) (string, error) {
	// 1. Generate embedding for the question
	questionEmbedding, err := rs.client.Embeddings(ctx, &gollama.EmbeddingRequest{
		Model:  "deepseek-r1:7b",
		Prompt: question,
	})
	if err != nil {
		return "", err
	}

	fmt.Sprint("Embeding %s", questionEmbedding)

	// 2. In a real system, you'd compare with document embeddings here
	// For demo, just use the first document
	context := documents[0]

	// 3. Generate answer with context
	prompt := fmt.Sprintf(`Based on the following context, answer the question.
    
Context: %s

Question: %s

Answer:`, context, question)

	resp, err := rs.client.Generate(ctx, &gollama.GenerateRequest{
		Model:  "deepseek-r1:7b",
		Prompt: prompt,
	})
	if err != nil {
		return "", err
	}

	return resp.Response, nil
}
