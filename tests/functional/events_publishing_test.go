//go:build functional

package functional_test

import (
	http2 "net/http"
	"slices"
	"testing"
	"time"

	"github.com/bruli/raspberryWaterSystem/internal/infra/http"
	"github.com/bruli/raspberryWaterSystem/tests/harness"
	"github.com/stretchr/testify/require"
)

func TestEventsPublishingDisabled(t *testing.T) {
	st := harness.StartWithEventsPublishingDisabled(t, appBinary)
	tests := []struct {
		name string
	}{
		{name: "is executed, then the execution log is saved and no event is written to the outbox"},
	}
	for _, tt := range tests {
		t.Run(`Given the app running with events publishing disabled,
		when a zone `+tt.name, func(t *testing.T) {
			t.Parallel()
			zone := newZone()
			st.CreateZone(t, zone)
			require.Equal(t, http2.StatusOK, st.Send(t, http2.MethodPost, "/zones/"+zone.Id+"/execute", http.ExecuteZoneRequest{Seconds: 1}))
			require.Eventually(t, func() bool {
				return slices.ContainsFunc(st.ExecutionLogs(t), func(log http.ExecutionLogsResponse) bool {
					return log.ZoneName == zone.Name && log.Seconds == 1
				})
			}, 15*time.Second, 200*time.Millisecond)
			require.Never(t, func() bool {
				return st.EventsInOutbox(t) > 0
			}, 3*time.Second, 200*time.Millisecond)
		})
	}
}
