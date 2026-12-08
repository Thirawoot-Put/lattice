package reportworker

import "github.com/segmentio/kafka-go"

func reader() *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{Topic: "account.changed"})
}
