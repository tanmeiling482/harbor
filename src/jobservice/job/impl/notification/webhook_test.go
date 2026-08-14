// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package notification

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goharbor/harbor/src/jobservice/job"
	"github.com/stretchr/testify/assert"
)

type mockJobContext struct {
	job.Interface
}

func (m *mockJobContext) GetLogger() job.Logger {
	return &mockLogger{}
}

type mockLogger struct {
	job.Logger
}

func (m *mockLogger) Infof(format string, args ...interface{}) {}
func (m *mockLogger) Errorf(format string, args ...interface{}) {}

func TestWebhookJob_Run(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	wj := &WebhookJob{
		client: server.Client(),
	}

	params := make(map[string]interface{})
	params["address"] = server.URL
	params["payload"] = "payload"

	err := wj.Run(&mockJobContext{}, params)
	assert.Nil(t, err)
}

func TestWebhookJob_RetryWithBody(t *testing.T) {
	payload := "payload"
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		bodyBytes, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, payload, string(bodyBytes))

		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	wj := &WebhookJob{
		client: server.Client(),
	}

	params := make(map[string]interface{})
	params["address"] = server.URL
	params["payload"] = payload

	err := wj.Run(&mockJobContext{}, params)
	assert.Nil(t, err)
	assert.Equal(t, 3, attempts)
}
