package topics

import (
	"fmt"
	"time"
)

type TopicInfo struct {
	MaxStorageSize   int64         // How many bytes should this topic have (max)
	MaxRetentionTime time.Duration // For how long should this topic keep entries (max)
	TopicName        string        // Unique name of topic
	Version          int           // Version of the data model
	Branch           string        // Branch of the topic (e.g. dev, prod, pr-123)
}

type TopicConfiguration[T any] struct {
	TopicInfo
}

func (t TopicInfo) FullTopicName() string {
	name := t.TopicName
	if t.Version > 0 {
		name = fmt.Sprintf("%s_v%d", name, t.Version)
	}
	if t.Branch != "" {
		name = fmt.Sprintf("%s_%s", name, t.Branch)
	}
	return name
}
