package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestAPIImportResolutionConflictMetricUsesExactBoundedCodeAndExports(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
	metrics, err := newAPIMetrics(provider.Meter("test"))
	if err != nil {
		t.Fatal(err)
	}
	metrics.ObserveResolutionConflict(context.Background(), importing.ResolutionConflictObservation{Code: importing.CodeVersionConflict})
	privateCode := importing.Code("record-" + uuid.NewString())
	metrics.ObserveResolutionConflict(context.Background(), importing.ResolutionConflictObservation{Code: privateCode})

	var collected metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &collected); err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{string(importing.CodeVersionConflict): 1, "unknown": 1}
	for _, scope := range collected.ScopeMetrics {
		for _, instrument := range scope.Metrics {
			if instrument.Name != "poi.import.resolution.conflicts" {
				continue
			}
			sum, ok := instrument.Data.(metricdata.Sum[int64])
			if !ok {
				t.Fatalf("resolution conflict metric data = %T", instrument.Data)
			}
			for _, point := range sum.DataPoints {
				found := false
				for _, item := range point.Attributes.ToSlice() {
					if item.Key == attribute.Key("code") {
						want[item.Value.AsString()] -= point.Value
						found = true
					}
				}
				if !found {
					t.Fatal("resolution conflict metric missing code label")
				}
			}
		}
	}
	for code, remaining := range want {
		if remaining != 0 {
			t.Fatalf("resolution conflict metric %s remaining = %d", code, remaining)
		}
	}

	base := prometheus.NewRegistry()
	base.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "api_default_sentinel"}, func() float64 { return 1 }))
	response := httptest.NewRecorder()
	newAPIInternalRouter(func(context.Context) error { return nil }, base, metrics.registry).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, `api_default_sentinel 1`) || !strings.Contains(body, `travel_china_api_poi_import_resolution_conflicts_total{code="POI_IMPORT_VERSION_CONFLICT"} 1`) || strings.Contains(body, string(privateCode)) {
		t.Fatalf("API metrics response = %d/%s", response.Code, body)
	}
}
