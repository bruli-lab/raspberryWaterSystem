package outbox

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type DiscardedEvents struct {
	tracer trace.Tracer
}

func NewDiscardedEvents(tracer trace.Tracer) DiscardedEvents {
	return DiscardedEvents{tracer: tracer}
}

func (d DiscardedEvents) Save(ctx context.Context, ev *Event) error {
	_, span := d.tracer.Start(ctx, "DiscardedEvents.Save")
	defer span.End()
	span.SetAttributes(attribute.String("event.type", ev.EventType), attribute.String("event.id", ev.ID))
	span.SetStatus(codes.Ok, "event discarded: events publishing disabled")
	return nil
}
