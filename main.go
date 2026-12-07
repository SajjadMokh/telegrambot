
package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"BOT/bot"
	"BOT/database"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

const (
	workerCount = 10
	queueSize   = 200
)

func startWorkerPool(
	workerCount int,
	queue <-chan tgbotapi.Update,
	botAPI *tgbotapi.BotAPI,
	db *sql.DB,
) {
	for i := 0; i < workerCount; i++ {
		go func(workerID int) {
			log.Printf(
				"[WORKER STARTED] WorkerID: %d",
				workerID,
			)

			for update := range queue {
				bot.HandleUpdate(
					botAPI,
					update,
					db,
				)
			}
		}(i + 1)
	}
}

func main() {

	// =============================
	// Load Environment Variables
	// =============================

	if err := godotenv.Load(); err != nil {
		log.Println(
			"[CONFIG] .env file not found, using environment variables",
		)
	}

	// =============================
	// Telegram Bot Token
	// =============================

	token := os.Getenv("BOT_TOKEN")

	if token == "" {
		log.Fatal("[CONFIG ERROR] BOT_TOKEN missing")
	}

	// =============================
	// Database
	// =============================

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("[CONFIG ERROR] DATABASE_URL missing")
	}

	db, err := database.Connect(databaseURL)

	if err != nil {
		log.Fatalf(
			"[STARTUP ERROR] Database connection failed: %v",
			err,
		)
	}

	defer db.Close()

	// =============================
	// Telegram Bot
	// =============================

	tgBot, err := tgbotapi.NewBotAPI(token)

	if err != nil {
		log.Fatalf(
			"[STARTUP ERROR] Telegram bot initialization failed: %v",
			err,
		)
	}

	log.Printf(
		"[BOT STARTED] BotUsername: @%s",
		tgBot.Self.UserName,
	)

	// =============================
	// Worker Pool
	// =============================

	updateQueue := make(chan tgbotapi.Update, queueSize)

	startWorkerPool(
		workerCount,
		updateQueue,
		tgBot,
		db,
	)

	log.Printf(
		"[WORKER POOL STARTED] Workers: %d | QueueSize: %d",
		workerCount,
		queueSize,
	)

	// =============================
	// Render URL
	// =============================

	domain := os.Getenv("RENDER_EXTERNAL_URL")

	if domain == "" {
		log.Fatal("[CONFIG ERROR] RENDER_EXTERNAL_URL missing")
	}

	webhookURL := strings.TrimRight(domain, "/") + "/telegram"

	// =============================
	// Telegram Webhook
	// =============================

	webhook, err := tgbotapi.NewWebhook(webhookURL)

	if err != nil {
		log.Fatalf(
			"[WEBHOOK ERROR] Failed to create webhook: %v",
			err,
		)
	}

	_, err = tgBot.Request(webhook)

	if err != nil {
		log.Fatalf(
			"[WEBHOOK ERROR] Failed to set webhook: %v",
			err,
		)
	}

	info, err := tgBot.GetWebhookInfo()

	if err != nil {
		log.Fatalf(
			"[WEBHOOK ERROR] Failed to get webhook info: %v",
			err,
		)
	}

	log.Printf(
		"[WEBHOOK SET] URL: %s",
		info.URL,
	)

	if info.LastErrorMessage != "" {
		log.Printf(
			"[WEBHOOK WARNING] LastError: %s",
			info.LastErrorMessage,
		)
	}

	// =============================
	// Telegram Update Endpoint
	// =============================

	http.HandleFunc("/telegram", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		var update tgbotapi.Update

		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			log.Printf(
				"[WEBHOOK ERROR] Failed to decode update: %v",
				err,
			)

			http.Error(
				w,
				"Invalid update",
				http.StatusBadRequest,
			)
			return
		}

		select {
		case updateQueue <- update:
			w.WriteHeader(http.StatusOK)

		default:
			log.Printf(
				"[QUEUE WARNING] Update queue is full | QueueSize: %d",
				queueSize,
			)

			http.Error(
				w,
				"Server is busy",
				http.StatusServiceUnavailable,
			)
		}
	})

	// =============================
	// Health Check
	// =============================

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(http.StatusOK)

		_, _ = w.Write(
			[]byte("Telegram Bot Running"),
		)
	})

	// =============================
	// HTTP Server
	// =============================

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Printf(
		"[HTTP SERVER STARTING] Port: %s",
		port,
	)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf(
			"[HTTP SERVER ERROR] Server stopped: %v",
			err,
		)
	}
}
