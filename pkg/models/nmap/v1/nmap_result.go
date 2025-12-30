package nmap_v1

import (
	"hacktastic-schemas/pkg/topics"
	"time"
)

type NmapResult struct {
	ID   int       `json:"id"`
	When time.Time `json:"when"`
}

var Topic = topics.TopicConfiguration[NmapResult]{
	TopicInfo: topics.TopicInfo{
		TopicName:        "nmap_results",
		MaxRetentionTime: time.Hour * 24 * 7, // 1 week
		MaxStorageSize:   1_000_000_000,      // 1 GB
		Version:          1,
	},
}
