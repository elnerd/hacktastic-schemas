package zgrab_v1

import (
	"hacktastic-schemas/pkg/models/hacktastic/v1"
	"hacktastic-schemas/pkg/topics"
	"time"

	"github.com/zmap/zgrab2"
)

type ZGrabResult struct {
	zgrab2.Grab
	Meta hacktastic_v1.HacktasticMeta
}

var Topic = topics.TopicConfiguration[ZGrabResult]{
	TopicInfo: topics.TopicInfo{
		TopicName:        "zgrab_results",
		MaxRetentionTime: time.Hour * 24 * 30, // 30 days
		MaxStorageSize:   10_000_000_000,      // 10 GB
		Version:          1,
	},
}
