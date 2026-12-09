package usage

import (
	"context"
	"testing"
	"time"

	"s3/internal/domain"
)

type recordingPublisher struct {
	events []domain.UsageEvent
}

func (p *recordingPublisher) Publish(_ context.Context, event domain.UsageEvent) error {
	p.events = append(p.events, event)
	return nil
}

func TestPublishSuccessfulTransferUploadAndTenant(t *testing.T) {
	p := &recordingPublisher{}
	SetPublisher(p)
	t.Cleanup(func() { SetPublisher(logPublisher{}) })

	start := time.Now().Add(-2 * time.Second)
	err := PublishSuccessfulTransfer(context.Background(), "file_upload", "trusted-owner", "bucket-1", "eu-west-1", 100, start)
	if err != nil {
		t.Fatalf("PublishSuccessfulTransfer() error = %v", err)
	}
	if len(p.events) != 1 {
		t.Fatalf("published events = %d, want 1", len(p.events))
	}
	event := p.events[0]
	if event.OwnerID != "trusted-owner" {
		t.Errorf("owner ID = %q, want trusted-owner", event.OwnerID)
	}
	if event.Kind != "file_upload" || event.Status != "completed" {
		t.Errorf("kind/status = %q/%q", event.Kind, event.Status)
	}
	if event.BytesIn != 100 || event.BytesOut != 0 {
		t.Errorf("bytes = in:%d out:%d, want in:100", event.BytesIn, event.BytesOut)
	}
	if event.EventID == "" || event.At.IsZero() {
		t.Error("event ID and timestamp must be populated")
	}
	if event.DurationSeconds <= 0 {
		t.Errorf("duration_seconds = %f, want > 0", event.DurationSeconds)
	}
	if event.AverageBytesPerSecond != float64(100)/event.DurationSeconds {
		t.Errorf("average throughput = %f, want %f", event.AverageBytesPerSecond, float64(100)/event.DurationSeconds)
	}
}

func TestPublishSuccessfulTransferDownloadBytesOut(t *testing.T) {
	p := &recordingPublisher{}
	SetPublisher(p)
	t.Cleanup(func() { SetPublisher(logPublisher{}) })

	err := PublishSuccessfulTransfer(context.Background(), "file_download", "owner-2", "bucket-2", "us-east-1", 256, time.Now())
	if err != nil {
		t.Fatalf("PublishSuccessfulTransfer() error = %v", err)
	}
	if len(p.events) != 1 {
		t.Fatalf("published events = %d, want 1", len(p.events))
	}
	event := p.events[0]
	if event.BytesOut != 256 || event.BytesIn != 0 {
		t.Errorf("bytes = in:%d out:%d, want out:256", event.BytesIn, event.BytesOut)
	}
}

func TestPublishSuccessfulTransferDoesNotPublishFailuresOrIncomplete(t *testing.T) {
	p := &recordingPublisher{}
	SetPublisher(p)
	t.Cleanup(func() { SetPublisher(logPublisher{}) })

	_ = PublishSuccessfulTransfer(context.Background(), "file_upload", "", "bucket", "region", 10, time.Now())
	_ = PublishSuccessfulTransfer(context.Background(), "file_download", "owner", "bucket", "region", -1, time.Now())

	if len(p.events) != 0 {
		t.Fatalf("published events = %d, want 0", len(p.events))
	}
}

func TestCalculateTransferMeasurementsZeroDuration(t *testing.T) {
	seconds, throughput := CalculateTransferMeasurements(1234, 0)
	if seconds != 0 || throughput != 0 {
		t.Fatalf("zero-duration measurements = (%f, %f), want (0, 0)", seconds, throughput)
	}
}
