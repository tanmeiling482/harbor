package notification

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goharbor/harbor/src/jobservice/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockLogger struct {
	mock.Mock
}

func (m *mockLogger) Infof(format string, args ...interface{}) {}
func (m *mockLogger) Warningf(format string, args ...interface{}) {}
func (m *mockLogger) Errorf(format string, args ...interface{}) {}
func (m *mockLogger) Debugf(format string, args ...interface{}) {}

type mockContext struct {
	mock.Mock
}

func (m *mockContext) Build(dep job.Interface) error {
	return nil
}

func (m *mockContext) GetLogger() job.Logger {
	return &mockLogger{}
}

func (m *mockContext) SystemContext() context.Context {
	return context.Background()
}

func (m *mockContext) Checkin(status string) error {
	return nil
}

func (m *mockContext) OPStatus() (job.OPStatus, error) {
	return job.OPStatusReady, nil
}

func TestWebhookJobRetry(t *testing.T) {
	payload := `{"event":"push"}`
	callCount := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, payload, string(body))

		if callCount == 1 {
			w.WriteHeader(http.StatusInternalServerError)
		} else {
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	wj := &WebhookJob{}
	ctx := &mockContext{}
	params := job.Parameters{
		"address": srv.URL,
		"payload": payload,
	}

	// First attempt fails with 500
	err := wj.Run(ctx, params)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "status code: 500")

	// Second attempt (retry) succeeds with 200
	err = wj.Run(ctx, params)
	assert.NoError(t, err)
	assert.Equal(t, 2, callCount)
}
