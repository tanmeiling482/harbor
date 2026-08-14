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
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/goharbor/harbor/src/jobservice/job"
	"github.com/goharbor/harbor/src/jobservice/logger"
)

// WebhookJob is the job to send webhook notification.
type WebhookJob struct {
	client *http.Client
}

// MaxFails is the max fails of webhook job.
const MaxFails = 3

// Run the webhook job
func (wj *WebhookJob) Run(ctx job.Interface, params map[string]interface{}) error {
	myLogger := ctx.GetLogger()
	myLogger.Infof("Start webhook job")

	address, payload, err := wj.parseParams(params)
	if err != nil {
		myLogger.Errorf("failed to parse params: %v", err)
		return err
	}

	req, err := http.NewRequest(http.MethodPost, address, strings.NewReader(payload))
	if err != nil {
		myLogger.Errorf("failed to create request: %v", err)
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	// add auth header if needed
	if authHeader, ok := params["authorization"]; ok {
		if authHeaderStr, ok := authHeader.(string); ok && len(authHeaderStr) > 0 {
			req.Header.Set("Authorization", authHeaderStr)
		}
	}

	var resp *http.Response
	for i := 0; i < 3; i++ {
		if req.GetBody != nil {
			req.Body, err = req.GetBody()
			if err != nil {
				myLogger.Errorf("failed to get request body: %v", err)
				return err
			}
		}
		resp, err = wj.client.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			break
		}
		if err != nil {
			myLogger.Errorf("failed to send webhook: %v", err)
		} else {
			myLogger.Errorf("failed to send webhook: %d", resp.StatusCode)
			if i < 2 && resp != nil {
				resp.Body.Close()
			}
		}
		if i < 2 {
			time.Sleep(time.Second * 2)
		}
	}

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send webhook: %d", resp.StatusCode)
	}

	myLogger.Infof("webhook job finished")
	return nil
}

func (wj *WebhookJob) parseParams(params map[string]interface{}) (string, string, error) {
	address, ok := params["address"]
	if !ok {
		return "", "", errors.New("missing address")
	}
	addressStr, ok := address.(string)
	if !ok {
		return "", "", errors.New("address is not string")
	}

	payload, ok := params["payload"]
	if !ok {
		return "", "", errors.New("missing payload")
	}
	payloadStr, ok := payload.(string)
	if !ok {
		return "", "", errors.New("payload is not string")
	}

	return addressStr, payloadStr, nil
}
