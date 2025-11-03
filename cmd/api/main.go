package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"

	"github.com/yuta-ron/ddd-tutorial/account/application"
	"github.com/yuta-ron/ddd-tutorial/account/infrastructure"
	"github.com/yuta-ron/ddd-tutorial/account/presentation"
)

func main() {
	// データベース接続
	db, err := connectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// 依存性注入 (Dependency Injection)
	// インフラ層
	eventSerializer := infrastructure.NewAccountEventSerializer()
	eventStore := infrastructure.NewPostgresEventStore(db, eventSerializer)
	accountRepository := infrastructure.NewEventSourcedAccountRepository(eventStore)
	queryService := infrastructure.NewPostgresAccountQueryService(db)
	eventProjector := infrastructure.NewEventProjector(db)

	// アプリケーション層
	commandHandler := application.NewAccountCommandHandler(accountRepository)

	// プレゼンテーション層
	accountHandler := presentation.NewAccountHTTPHandler(commandHandler, queryService)

	// ルーター設定
	router := mux.NewRouter()
	accountHandler.RegisterRoutes(router)

	// ヘルスチェック
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// サーバー起動
	port := getEnv("PORT", "8080")
	log.Printf("Starting server on port %s...", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Note: eventProjectorは将来的にイベントハンドラとして使用
	// 例: イベントストアからイベントを購読し、リードモデルを更新
	_ = eventProjector
}

func connectDB() (*sql.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "bankdb")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
