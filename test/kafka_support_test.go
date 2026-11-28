package bookoverflow_test

import (
	"context"
	"testing"
	"time"

	"github.com/deployagram/deployagram-go-bookoverflow-gotest-httpmock-franzgo-demo/bookoverflow"
	"github.com/deployagram/deployagram-go-bookoverflow-gotest-httpmock-franzgo-demo/internal/registry"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

// givenUniqueTopic creates a topic of its own for the test, and returns its name.
func givenUniqueTopic(t *testing.T) string {
	t.Helper()
	topic := topicBase + "-" + randomSuffix(t)
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	require.NoError(t, err)
	t.Cleanup(client.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err = kadm.NewClient(client).CreateTopic(ctx, 1, 1, nil, topic)
	require.NoError(t, err)
	return topic
}

// readOneSuggestion reads the first message on topic from the beginning, and decodes it.
func readOneSuggestion(t *testing.T, brokers []string, topic string, reg *registry.Client) bookoverflow.SuggestionMessage {
	t.Helper()
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...), kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	require.NoError(t, err)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for {
		fetches := client.PollFetches(ctx)
		require.NoError(t, ctx.Err(), "no message arrived on %s", topic)
		var record *kgo.Record
		fetches.EachRecord(func(r *kgo.Record) {
			if record == nil {
				record = r
			}
		})
		if record == nil {
			continue
		}
		var message bookoverflow.SuggestionMessage
		require.NoError(t, reg.Decode(ctx, record.Value, &message))
		return message
	}
}
