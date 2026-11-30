package components

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"resty.dev/v3"
)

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
	response, err := this.restClient.R().SetContext(ctx).Get(path)
	return response, this.explainConnectionFailure(err)
}

func (this *HTTPClient) Post(ctx context.Context, path string, body any) (*resty.Response, error) {
	response, err := this.restClient.R().SetContext(ctx).SetBody(body).Post(path)
	return response, this.explainConnectionFailure(err)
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
