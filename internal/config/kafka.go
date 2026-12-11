package config

import kafka "github.com/segmentio/kafka-go"

const (
	ArticleEventsTopic    = "article.events"
	ArticleEventsDLQTopic = "article.events.dlq"
)

// NewKafkaReader creates a Kafka reader for the provided topic and group.
func NewKafkaReader(config KafkaConfig, topic string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: config.Brokers,
		GroupID: config.GroupID,
		Topic:   topic,
	})
}

// NewKafkaWriter creates a Kafka writer for the provided topic.
func NewKafkaWriter(config KafkaConfig, topic string) *kafka.Writer {
	return &kafka.Writer{
		Addr:     kafka.TCP(config.Brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
}
