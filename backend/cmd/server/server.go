package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/larsa/pwa-counter/backend/internal/db"
	"github.com/larsa/pwa-counter/backend/internal/email"
	"github.com/larsa/pwa-counter/backend/internal/logging"
	"github.com/larsa/pwa-counter/backend/internal/version"
	httpHandlers "github.com/larsa/pwa-counter/backend/internal/http"
	_ "github.com/lib/pq"
	redis "github.com/redis/go-redis/v9"
)

var dbConn *sql.DB

func main() {
    fmt.Printf("Starting Counters Backend version %s\n", version.BackendVersion)

    // --- Redis client setup -------------------------------------------------
    // The REST API now leverages a Redis instance for session storage.
    // A global client is shared across request handlers to avoid
    // re‑creating connections for each request.
    redisAddr := os.Getenv("REDIS_ADDR")
    if redisAddr == "" {
        redisAddr = "localhost:6379"
    }
    rdb := redis.NewClient(&redis.Options{Addr: redisAddr})


    var err error
    status := rdb.Ping(context.Background())
    if err := status.Err(); err != nil {
        log.Printf("Warning: Redis is not responding on startup: %v", err)
    }
    httpHandlers.SetRedisClient(rdb)

    // Initialize Slack error logger (optional — no-op if URL is empty).
    slackLogger := logging.NewSlackLogger(os.Getenv("SLACK_WEBHOOK_URL"))
    logging.SetSlackLogger(slackLogger)

    // Ensure required environment variables are set.
    redirectURI := os.Getenv("GOOGLE_REDIRECT_URI")
    if redirectURI == "" {
        fmt.Println("Error: GOOGLE_REDIRECT_URI environment variable is not set")
        os.Exit(1)
    }

    smtpVars := []string{"SMTP_HOST", "SMTP_PORT", "SMTP_USER", "SMTP_PASS"}
    for _, v := range smtpVars {
        if os.Getenv(v) == "" {
            fmt.Printf("Error: %s environment variable is not set\n", v)
            os.Exit(1)
        }
    }

    // otherwise fall back to the default Postgres container settings.
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        dsn = "postgres://postgres:postgres@localhost:5432/counters?sslmode=disable"
    }

    dbConn, err = sql.Open("postgres", dsn)
    if err != nil {
        panic(err)
    }
    if err = dbConn.Ping(); err != nil {
        panic(err)
    }

    // Register the database handle with the internal db package so that
    // other packages can use it.
    db.SetDB(dbConn)

    // Run database migrations on startup. Delegated to the internal
    // database package for better separation of concerns.
    db.RunMigrations(dbConn, "file://./migrations")

    // Start the background worker for initial invite notifications
    go func() {
        ticker := time.NewTicker(5 * time.Minute)
        defer ticker.Stop()
        for range ticker.C {
            count, err := db.ProcessInitialInvites(email.SendEmail)
            if err != nil {
                log.Printf("Error processing initial invites: %v", err)
                logging.Global.LogError("ProcessInitialInvites", "Error processing initial invites", err)
            } else if count > 0 {
                log.Printf("Sent %d initial invite emails", count)
            }
        }
    }()

    // Start the background worker for invite reminders
    go func() {
        ticker := time.NewTicker(1 * time.Hour)
        defer ticker.Stop()
        for range ticker.C {
            count, err := db.ProcessReminderInvites(email.SendEmail)
            if err != nil {
                log.Printf("Error processing invite reminders: %v", err)
                logging.Global.LogError("ProcessReminderInvites", "Error processing invite reminders", err)
            } else if count > 0 {
                log.Printf("Sent %d invite reminders", count)
            }
        }
    }()

    ctx := context.Background()

    // HTTP/REST server setup – routes registered in router.go

    // Initialize prometheus counters count
    activeCount, err := db.GetCountersCount(ctx, false)
    if err != nil {
        log.Printf("Failed to initialize active counters metric: %v", err)
        logging.Global.LogError("startup", "Failed to initialize active counters metric", err)
    } else {
        for i := 0; i < activeCount; i++ {
            httpHandlers.CountersTotal.Inc()
        }
    }
    deletedCount, err := db.GetCountersCount(ctx, true)
    if err != nil {
        log.Printf("Failed to initialize deleted counters metric: %v", err)
        logging.Global.LogError("startup", "Failed to initialize deleted counters metric", err)
    } else {
        for i := 0; i < deletedCount; i++ {
            httpHandlers.CountersDeletedTotal.Inc()
        }
    }

    // Initialize prometheus deleted user count
    delCount, err := db.GetDeletedUsersCount(ctx)
    if err != nil {
        log.Printf("Failed to initialize deleted user count metric: %v", err)
        logging.Global.LogError("startup", "Failed to initialize deleted user count metric", err)
    } else {
        for i := 0; i < delCount; i++ {
            httpHandlers.UsersDeletedCount.Inc()
        }
    }

    // HTTP/REST server setup – routes registered in router.go
    mux := httpHandlers.NewRouter()

    fmt.Println("Listening on :8081")
    if err := http.ListenAndServe(":8081", mux); err != nil {
        panic(err)
    }
}
