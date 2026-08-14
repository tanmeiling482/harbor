package notification

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/goharbor/harbor/src/jobservice/job"
	"github.com/goharbor/harbor/src/jobservice/logger"
)

// WebhookJob is the job for sending webhook notifications
type WebhookJob struct{}

// MaxFails ...
func (wj *WebhookJob) MaxFails() uint {
	return 3
}

// MaxBackoffs ...
func (wj *WebhookJob) MaxBackoffs() uint {
	return 3
}

// ShouldRetry ...
func (wj *WebhookJob) ShouldRetry() bool {
	return true
}

// Validate ...
func (wj *WebhookJob) Validate(params job.Parameters) error {
	return nil
}

// Run ...
func (wj *WebhookJob) Run(ctx job.Context, params job.Parameters) error {
	logger := ctx.GetLogger()
	logger.Infof("Start webhook job")

	var (
		address string
		payload string
	)

	val, ok := params["address"]
	if !ok {
		return errors.New("missing address parameter")
	}
	address, ok = val.(string)
	if !ok {
		return errors.New("address parameter is not a string")
	}

	val, ok = params["payload"]
	if !ok {
		return errors.New("missing payload parameter")
	}
	payload, ok = val.(string)
	if !ok {
		return errors.New("payload parameter is not a string")
	}

	var authHeader string
	val, ok = params["auth_header"]
	if ok {
		authHeader, ok = val.(string)
		if !ok {
			return errors.New("auth_header parameter is not a string")
		}
	}

	var insecure bool
	val, ok = params["insecure"]
	if ok {
		insecure, ok = val.(bool)
		if !ok {
			return errors.New("insecure parameter is not a boolean")
		}
	}

	payloadBytes := []byte(payload)
	req, err := http.NewRequestWithContext(ctx.SystemContext(), http.MethodPost, address, bytes.NewReader(payloadBytes))
	if err != nil {
		return err
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(payloadBytes)), nil
	}

	req.Header.Set("Content-Type", "application/json")
	if len(authHeader) > 0 {
		req.Header.Set("Authorization", authHeader)
	}

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: insecure,
			},
		},
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to send webhook, status code: %d", resp.StatusCode)
	}

	logger.Infof("Webhook sent successfully")
	return nil
}
