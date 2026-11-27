package outbox_test

import (
	"testing"
	"time"

	"github.com/bruli/raspberryWaterSystem/internal/infra/outbox"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestDiscardedEventsSave(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	executionLog, err := outbox.NewFromExecutionLog(t.Context(), outbox.ExecutionLog{Seconds: 10, ZoneName: "zone", ExecutedAt: now}, now)
	require.NoError(t, err)
	weather, err := outbox.NewFromWeather(t.Context(), outbox.Weather{Temperature: 20, Humidity: 50}, now)
	require.NoError(t, err)
	tests := []struct {
		name string
		ev   *outbox.Event
	}{
		{name: "with an execution log event, then it returns no error", ev: executionLog},
		{name: "with a weather event, then it returns no error", ev: weather},
	}
	for _, tt := range tests {
		t.Run(`Given a DiscardedEvents, when Save method is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			events := outbox.NewDiscardedEvents(noop.NewTracerProvider().Tracer("test"))
			require.NoError(t, events.Save(t.Context(), tt.ev))
		})
	}
}
