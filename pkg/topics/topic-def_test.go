package topics

import (
	"testing"
)

func TestTopicInfo_FullTopicName(t *testing.T) {
	tests := []struct {
		name      string
		topicInfo TopicInfo
		expected  string
	}{
		{
			name: "Only TopicName",
			topicInfo: TopicInfo{
				TopicName: "test",
			},
			expected: "test",
		},
		{
			name: "TopicName and Version",
			topicInfo: TopicInfo{
				TopicName: "test",
				Version:   1,
			},
			expected: "test_v1",
		},
		{
			name: "TopicName and Branch",
			topicInfo: TopicInfo{
				TopicName: "test",
				Branch:    "dev",
			},
			expected: "test_dev",
		},
		{
			name: "TopicName, Version and Branch",
			topicInfo: TopicInfo{
				TopicName: "test",
				Version:   1,
				Branch:    "dev",
			},
			expected: "test_v1_dev",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.topicInfo.FullTopicName(); got != tt.expected {
				t.Errorf("TopicInfo.FullTopicName() = %v, want %v", got, tt.expected)
			}
		})
	}
}
