package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/corpdock-ai/dockbridge/gateway/internal/gateway"
)

func main() {
	dsn := os.Getenv("DOCKBRIDGE_DSN")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	cfg := gateway.Config{
		Addr:          envOrDefault("DOCKBRIDGE_ADDR", ":8787"),
		AuthToken:     os.Getenv("DOCKBRIDGE_AUTH_TOKEN"),
		RulesPath:     envOrDefault("DOCKBRIDGE_RULES_PATH", "../rules/wecom-5.0.x.json"),
		DSN:           dsn,
		DBPath:        envOrDefault("DOCKBRIDGE_DB_PATH", "./data/dockbridge.db"),
		WebDir:        envOrDefault("DOCKBRIDGE_WEB_DIR", "../web/dist"),
		WebhookURL:    os.Getenv("DOCKBRIDGE_WEBHOOK_URL"),
		OpenAIBaseURL: os.Getenv("DOCKBRIDGE_OPENAI_BASE_URL"),
		OpenAIAPIKey:  os.Getenv("DOCKBRIDGE_OPENAI_API_KEY"),
		OpenAIModel:   envOrDefault("DOCKBRIDGE_OPENAI_MODEL", "gpt-4o-mini"),
	}

	srv, err := gateway.NewServer(cfg)
	if err != nil {
		log.Fatalf("init dockbridge gateway: %v", err)
	}

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("[dockbridge] gateway listening on %s (rules=%s)", cfg.Addr, cfg.RulesPath)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("gateway exited: %v", err)
	}
}

func envOrDefault(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
