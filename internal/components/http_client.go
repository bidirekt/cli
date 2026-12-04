package components

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"syscall"
	"time"

	"resty.dev/v3"
)

var retryDelays = []time.Duration{time.Second, 2 * time.Second}

type HTTPClient struct {
	restClient    *resty.Client
	unreachableAt *BrokerUnreachableError
}

func NewHTTPClient() *HTTPClient {
	httpClient := &HTTPClient{
		restClient: resty.New(),
	}

	httpClient.
		restClient.
		SetHeader("Content-Type", "application/json").
		SetHeader("Accept", "application/json").
		AddResponseMiddleware(explainUpgradeRequired)

	return httpClient
}

func (this *HTTPClient) StdClient() *http.Client {
	return this.restClient.Client()
}

func (this *HTTPClient) UseBroker(brokerURL, apiKey string) {
	this.restClient.SetBaseURL(brokerURL)
	if apiKey != "" {
		this.restClient.SetHeader("Authorization", "Bearer "+apiKey)
	}
}

func (this *HTTPClient) UseCliVersion(version string) {
	this.restClient.SetHeader("Bidirekt-Cli-Version", version)
}

func (this *HTTPClient) ExplainAuthFailures(brokerURL string) {
	broker := RedactedURL(brokerURL)
	this.restClient.AddResponseMiddleware(func(_ *resty.Client, response *resty.Response) error {
		switch response.StatusCode() {
		case http.StatusUnauthorized:
			return NotSignedInError{BrokerURL: broker}
		case http.StatusForbidden:
			return ForbiddenError{BrokerURL: broker}
		default:
			return nil
		}
	})
}

func (this *HTTPClient) ExplainConnectionFailures(brokerURL, origin string) {
	this.unreachableAt = &BrokerUnreachableError{BrokerURL: RedactedURL(brokerURL), Origin: origin}
}

func (this *HTTPClient) Get(ctx context.Context, path string) (*resty.Response, error) {
	return this.sendRetryingTransientFailures(ctx, func() (*resty.Response, error) {
		return this.restClient.R().SetContext(ctx).Get(path)
	})
}

func (this *HTTPClient) Post(ctx context.Context, path string, body any) (*resty.Response, error) {
	return this.sendRetryingTransientFailures(ctx, func() (*resty.Response, error) {
		return this.restClient.R().SetContext(ctx).SetBody(body).Post(path)
	})
}

func (this *HTTPClient) sendRetryingTransientFailures(ctx context.Context, send func() (*resty.Response, error)) (*resty.Response, error) {
	response, err := send()
	for _, delay := range retryDelays {
		if ctx.Err() != nil || !isTransientFailure(response, err) {
			break
		}

		select {
		case <-ctx.Done():
			return response, this.explainConnectionFailure(err)
		case <-time.After(delay):
		}

		response, err = send()
	}
	return response, this.explainConnectionFailure(err)
}

func isTransientFailure(response *resty.Response, err error) bool {
	if err == nil {
		switch response.StatusCode() {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		default:
			return false
		}
	}

	var dnsErr *net.DNSError
	return errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.As(err, &dnsErr)
}

func (this *HTTPClient) explainConnectionFailure(err error) error {
	var transportErr *url.Error
	if this.unreachableAt == nil || !errors.As(err, &transportErr) || errors.Is(err, context.Canceled) {
		return err
	}

	unreachable := *this.unreachableAt
	unreachable.Cause = transportErr.Err
	return unreachable
}

func explainUpgradeRequired(_ *resty.Client, response *resty.Response) error {
	if response.StatusCode() != http.StatusUpgradeRequired {
		return nil
	}

	var upgradeRequired UpgradeRequiredError
	if err := json.Unmarshal(response.Bytes(), &upgradeRequired); err != nil {
		return fmt.Errorf("cannot parse upgrade required response: %w", err)
	}
	return upgradeRequired
}
