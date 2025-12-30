package mq

import "context"

// MQTopicCommonInterface defines methods that is used to publish message to a topic and the callback for handling messages
type MQTopicCommonInterface[T any] interface {
	Send(ctx context.Context, data T) error
	On(callback func(context.Context, T))
}
