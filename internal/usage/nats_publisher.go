package usage

import (
	"context"

	"s3/internal/domain"
)

type usageJetStreamPublisher interface {
	PublishUsageEvent(ctx context.Context, event domain.UsageEvent) error
}

type natsPublisher struct {
	adapter usageJetStreamPublisher
}

func NewNATSPublisher(adapter usageJetStreamPublisher) Publisher {
	return &natsPublisher{adapter: adapter}
}

func (p *natsPublisher) Publish(ctx context.Context, event domain.UsageEvent) error {
	return p.adapter.PublishUsageEvent(ctx, event)
}
