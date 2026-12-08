package accountapi

import (
	"context"
	"database/sql"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

func inspectAccount(ctx context.Context, db *sql.DB, cache *redis.Client) {
	db.QueryContext(ctx, "SELECT id, balance FROM accounts")
	dynamicSQL := "SELECT id FROM " + "accounts"
	db.QueryContext(ctx, dynamicSQL)
	cache.Get(ctx, "account:42")
	dynamicKey := "account:" + "42"
	cache.Get(ctx, dynamicKey)
	_ = kafka.Message{Topic: "account.changed"}
}
