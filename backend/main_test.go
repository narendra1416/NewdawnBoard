// Starter test for env() so `go test ./...` does real work in CI. No DB needed.
package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

func TestEnvReturnsFallbackWhenUnset(t *testing.T) {
	os.Unsetenv("NEWDAWNBOARD_TEST_KEY")
	if got := env("NEWDAWNBOARD_TEST_KEY", "fallback"); got != "fallback" {
		t.Errorf("env() = %q, want %q", got, "fallback")
	}
}

func TestEnvReturnsValueWhenSet(t *testing.T) {
	os.Setenv("NEWDAWNBOARD_TEST_KEY", "real")
	defer os.Unsetenv("NEWDAWNBOARD_TEST_KEY")
	if got := env("NEWDAWNBOARD_TEST_KEY", "fallback"); got != "real" {
		t.Errorf("env() = %q, want %q", got, "real")
	}
}

func TestPrometheusMiddlewareRecordsRouteAndStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(prometheusMiddleware())
	router.GET("/tasks/:id", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/tasks/42", nil))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}

	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}

	for _, family := range families {
		if family.GetName() != "newdawnboard_http_requests_total" {
			continue
		}
		for _, metric := range family.GetMetric() {
			labels := make(map[string]string)
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			if labels["method"] == http.MethodGet &&
				labels["route"] == "/tasks/:id" &&
				labels["status"] == "204" &&
				metric.GetCounter().GetValue() > 0 {
				return
			}
		}
	}

	t.Fatal("expected request counter for GET /tasks/:id with status 204")
}
