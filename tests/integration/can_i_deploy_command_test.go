package integration_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/bidirekt/cli/internal/components"
	"github.com/bidirekt/cli/internal/features/can_i_deploy"
	"github.com/bidirekt/cli/internal/reports"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanIDeployCommand(t *testing.T) {
	const (
		brokerURL   = "http://localhost:8080"
		participant = "front"
		version     = "v1"
		environment = "production"
		endpoint    = brokerURL + "/api/can-i-deploy"
	)

	t.Run("deployable verdict posts participant+version+environment, prints deployable, exits 0", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		var capturedBody []byte
		httpmock.RegisterResponder(http.MethodPost, endpoint,
			func(req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				if err != nil {
					return nil, err
				}
				capturedBody = body
				return httpmock.NewStringResponse(http.StatusOK, `{"message":"contract checked successfully","deployable":true,"verdict":[{"name":"front"},{"plain":" v1 can be deployed to "},{"name":"production"}],"compared":[{"plain":"nothing deployed in "},{"name":"production"},{"plain":" to compare with"}],"results":{}}`), nil
			})

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{participant, "--version", version, "--environment", environment})

		err := command.Execute()

		require.NoError(t, err)
		assert.Equal(t, 1, httpmock.GetCallCountInfo()["POST "+endpoint])
		assert.JSONEq(t, `{"participant":"front","version":"v1","environment":"production"}`, string(capturedBody))
		assert.Equal(t, "front v1 can be deployed to production\nnothing deployed in production to compare with\n", out.String())
		assert.Empty(t, errOut.String())
	})

	t.Run("deployable verdict names the counterparts it was compared with, in alphabetical order", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		responseBody := `{
  "message": "contract checked successfully",
  "participant": "front",
  "version": "v1",
  "environment": "production",
  "deployable": true,
  "verdict": [{ "name": "front" }, { "plain": " v1 can be deployed to " }, { "name": "production" }],
  "compared": [{ "plain": "compared with: " }, { "name": "admin" }, { "plain": ", " }, { "name": "site" }],
  "results": {
    "admin": { "deployable": true, "participantVersion": "v2", "header": [{ "name": "admin" }, { "plain": " (v2, deployed)" }], "resources": [], "fields": [] },
    "site": { "deployable": true, "participantVersion": "v4", "header": [{ "name": "site" }, { "plain": " (v4, deployed)" }], "resources": [], "fields": [] }
  }
}`
		httpmock.RegisterResponder(http.MethodPost, endpoint,
			httpmock.NewStringResponder(http.StatusOK, responseBody))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{participant, "--version", version, "--environment", environment})

		err := command.Execute()

		require.NoError(t, err)
		assert.Equal(t, "front v1 can be deployed to production\ncompared with: admin, site\n", out.String())
		assert.Empty(t, errOut.String())
	})

	t.Run("not-deployable verdict prints the human report, exits non-zero, no Error: line", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		responseBody := `{
  "message": "contract checked successfully",
  "participant": "front",
  "version": "v1",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "front" }, { "plain": " v1 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "payments": {
      "deployable": false,
      "participantVersion": "v2",
      "header": [{ "name": "payments" }, { "plain": " (v2, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "PUT", "path": "/payments/*" },
          "title": [{ "code": "PUT /payments/*" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [{ "text": [{ "plain": "some_future_reason (property: $.amount)" }], "causes": [], "fixes": [], "graph": null, "breaks": [{ "reason": "some_future_reason", "role": "consumer" }] }]
            }
          ]
        }
      ],
      "fields": [
        {
          "field": [{ "code": "UpdatePaymentRequest.currency" }],
          "text": [{ "name": "front" }, { "plain": " doesn't send it, but " }, { "name": "payments" }, { "plain": " requires it" }],
          "fixes": [{ "participant": "front", "beingDeployed": true, "action": "send it" }, { "participant": "payments", "beingDeployed": false, "action": "stop requiring it, then mark it optional there" }],
          "places": [
            {
              "at": [
                { "code": "PUT /payments/*" },
                { "plain": " request at " },
                { "code": "\"$.currency\"" },
                { "plain": " (" },
                { "name": "payments" },
                { "plain": ": " },
                { "code": "UpdatePaymentRequest.currency" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_missing_in_consumer", "role": "consumer" }]
            }
          ],
          "graph": null
        }
      ]
    },
    "users": { "deployable": true, "participantVersion": "v3", "header": [{ "name": "users" }, { "plain": " (v3, deployed)" }], "resources": [], "fields": [] }
  }
}`
		httpmock.RegisterResponder(http.MethodPost, endpoint,
			httpmock.NewStringResponder(http.StatusOK, responseBody))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{participant, "--version", version, "--environment", environment})

		err := command.Execute()

		require.Error(t, err)
		assert.Equal(t, `front v1 cannot be deployed to production

payments (v2, deployed):
  PUT /payments/*
    response 200:
      - some_future_reason (property: $.amount)
  UpdatePaymentRequest.currency — front doesn't send it, but payments requires it
    → front: send it
    → payments: stop requiring it, then mark it optional there
      · PUT /payments/* request at "$.currency" (payments: UpdatePaymentRequest.currency)
`, out.String())
		assert.NotContains(t, errOut.String(), "Error:")
	})

	t.Run("counterpart version omitted from the block header when null", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		responseBody := `{
  "message": "contract checked successfully",
  "participant": "front",
  "version": "v1",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "front" }, { "plain": " v1 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "payments": {
      "deployable": false,
      "participantVersion": null,
      "header": [{ "name": "payments" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "GET", "path": "/payments/*" },
          "title": [{ "code": "GET /payments/*" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [
                {
                  "text": [{ "name": "front" }, { "plain": " calls " }, { "code": "GET /payments/*" }, { "plain": ", but " }, { "name": "payments" }, { "plain": " doesn't provide it" }],
                  "causes": [],
                  "fixes": [{ "participant": "front", "beingDeployed": true, "action": "stop calling it" }, { "participant": "payments", "beingDeployed": false, "action": "publish it" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        }
      ],
      "fields": []
    }
  }
}`
		httpmock.RegisterResponder(http.MethodPost, endpoint,
			httpmock.NewStringResponder(http.StatusOK, responseBody))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{participant, "--version", version, "--environment", environment})

		err := command.Execute()

		require.Error(t, err)
		assert.Equal(t, `front v1 cannot be deployed to production

payments:
  GET /payments/*
    response 200:
      - front calls GET /payments/*, but payments doesn't provide it
        → front: stop calling it
        → payments: publish it
`, out.String())
	})

	t.Run("a status or request body the provider lacks on a method it has is told apart from a missing method", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		responseBody := `{
  "message": "contract checked successfully",
  "participant": "site",
  "version": "v1",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "site" }, { "plain": " v1 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "api": {
      "deployable": false,
      "participantVersion": null,
      "header": [{ "name": "api" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "POST", "path": "/api/files" },
          "title": [{ "code": "POST /api/files" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 201",
              "lines": [
                {
                  "text": [{ "name": "site" }, { "plain": " reads response 201, but " }, { "name": "api" }, { "plain": " declares no response" }],
                  "causes": [],
                  "fixes": [{ "participant": "site", "beingDeployed": true, "action": "stop reading it" }, { "participant": "api", "beingDeployed": false, "action": "answer 201" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_interaction_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        },
        {
          "resource": { "protocol": "rest", "method": "DELETE", "path": "/api/newsletter/unsubscribe" },
          "title": [{ "code": "DELETE /api/newsletter/unsubscribe" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 204",
              "lines": [
                {
                  "text": [{ "name": "site" }, { "plain": " calls " }, { "code": "DELETE /api/newsletter/unsubscribe" }, { "plain": ", but " }, { "name": "api" }, { "plain": " doesn't provide it" }],
                  "causes": [],
                  "fixes": [{ "participant": "site", "beingDeployed": true, "action": "stop calling it" }, { "participant": "api", "beingDeployed": false, "action": "publish it" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        },
        {
          "resource": { "protocol": "rest", "method": "POST", "path": "/api/newsletter/unsubscribe" },
          "title": [{ "code": "POST /api/newsletter/unsubscribe" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [
                {
                  "text": [{ "name": "site" }, { "plain": " reads response 200, but " }, { "name": "api" }, { "plain": " answers only 204" }],
                  "causes": [],
                  "fixes": [{ "participant": "site", "beingDeployed": true, "action": "read response 204" }, { "participant": "api", "beingDeployed": false, "action": "answer 200" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_interaction_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        },
        {
          "resource": { "protocol": "rest", "method": "POST", "path": "/api/users/*/restore" },
          "title": [{ "code": "POST /api/users/*/restore" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "request",
              "lines": [
                {
                  "text": [{ "name": "site" }, { "plain": " sends a request body, but " }, { "name": "api" }, { "plain": " declares none" }],
                  "causes": [],
                  "fixes": [{ "participant": "site", "beingDeployed": true, "action": "stop sending it" }, { "participant": "api", "beingDeployed": false, "action": "accept a request body" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_interaction_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        }
      ],
      "fields": []
    }
  }
}`
		httpmock.RegisterResponder(http.MethodPost, endpoint,
			httpmock.NewStringResponder(http.StatusOK, responseBody))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{"site", "--version", version, "--environment", environment})

		err := command.Execute()

		require.Error(t, err)
		assert.Equal(t, `site v1 cannot be deployed to production

api:
  POST /api/files
    response 201:
      - site reads response 201, but api declares no response
        → site: stop reading it
        → api: answer 201
  DELETE /api/newsletter/unsubscribe
    response 204:
      - site calls DELETE /api/newsletter/unsubscribe, but api doesn't provide it
        → site: stop calling it
        → api: publish it
  POST /api/newsletter/unsubscribe
    response 200:
      - site reads response 200, but api answers only 204
        → site: read response 204
        → api: answer 200
  POST /api/users/*/restore
    request:
      - site sends a request body, but api declares none
        → site: stop sending it
        → api: accept a request body
`, out.String())
		assert.Empty(t, errOut.String())
	})

	t.Run("a GraphQL counterpart prints like a REST one, exits silently non-zero", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		httpmock.RegisterResponder(http.MethodPost, endpoint, httpmock.NewStringResponder(http.StatusOK, `{
  "message": "contract checked successfully",
  "participant": "front",
  "version": "v1",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "front" }, { "plain": " v1 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "payments": {
      "deployable": false,
      "participantVersion": "v2",
      "header": [{ "name": "payments" }, { "plain": " (v2, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "graphql", "operation": "query", "field": "payment" },
          "title": [{ "code": "query payment" }],
          "lines": [
            {
              "text": [{ "name": "front" }, { "plain": " calls " }, { "code": "query payment" }, { "plain": ", but " }, { "name": "payments" }, { "plain": " doesn't provide it" }],
              "causes": [],
              "fixes": [{ "participant": "front", "beingDeployed": true, "action": "stop calling it" }, { "participant": "payments", "beingDeployed": false, "action": "publish it" }],
              "graph": null,
              "breaks": [{ "reason": "provider_resource_not_found", "role": "consumer" }]
            }
          ],
          "interactions": []
        }
      ],
      "fields": []
    }
  }
}`))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{participant, "--version", version, "--environment", environment})

		err := command.Execute()

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, `front v1 cannot be deployed to production

payments (v2, deployed):
  query payment
    - front calls query payment, but payments doesn't provide it
      → front: stop calling it
      → payments: publish it
`, out.String())
		assert.Empty(t, errOut.String())
	})

	t.Run("a broker that sends no report text is refused, printing nothing", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		httpmock.RegisterResponder(http.MethodPost, endpoint, httpmock.NewStringResponder(http.StatusOK, `{
  "message": "contract checked successfully",
  "participant": "front",
  "version": "v1",
  "environment": "production",
  "deployable": false,
  "results": {
    "payments": {
      "deployable": false,
      "participantVersion": "v2",
      "endpoints": { "/payments/*": { "get": { "200": [{ "reason": "provider_resource_not_found", "role": "consumer" }] } } }
    }
  }
}`))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{participant, "--version", version, "--environment", environment})

		err := command.Execute()

		require.EqualError(t, err, "this bidirekt needs a broker that sends the report text (0.14.0 or later); upgrade the broker")
		assert.NotErrorIs(t, err, reports.ErrSilent)
		assert.Empty(t, out.String())
		assert.Empty(t, errOut.String())
	})

	t.Run("non-2xx response returns the broker message as the error", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()

		httpmock.RegisterResponder(http.MethodPost, endpoint,
			httpmock.NewStringResponder(http.StatusNotFound, `{"message":"participant not found"}`))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{"ghost", "--version", version, "--environment", environment})

		err := command.Execute()

		require.Error(t, err)
		assert.NotErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, "cannot query can-i-deploy from broker: participant not found", err.Error())
		assert.Empty(t, out.String())
		assert.Empty(t, errOut.String())
	})

	t.Run("missing --version fails before any request", func(t *testing.T) {
		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		defer httpmock.DeactivateAndReset()
		httpmock.RegisterNoResponder(httpmock.NewErrorResponder(errors.New("unexpected request to the broker")))

		command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs([]string{participant, "--environment", environment})

		err := command.Execute()

		require.Error(t, err)
		assert.Zero(t, httpmock.GetTotalCallCount())
	})

	for _, test := range []struct {
		name   string
		status int
		err    error
	}{
		{name: "a 401 returns NotSignedInError", status: http.StatusUnauthorized, err: components.NotSignedInError{BrokerURL: brokerURL}},
		{name: "a 403 returns ForbiddenError", status: http.StatusForbidden, err: components.ForbiddenError{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			httpClient := components.NewHTTPClient()
			httpClient.UseBroker(brokerURL, "bdk_acme")
			httpClient.ExplainAuthFailures(brokerURL)
			httpmock.ActivateNonDefault(httpClient.StdClient())
			defer httpmock.DeactivateAndReset()

			httpmock.RegisterMatcherResponder(http.MethodPost, endpoint, httpmock.HeaderIs("Authorization", "Bearer bdk_acme"),
				httpmock.NewStringResponder(test.status, `{"message":"refused"}`))

			command := can_i_deploy.NewCanIDeployCommand(can_i_deploy.NewCanIDeployClient(httpClient))
			var out, errOut bytes.Buffer
			command.SetOut(&out)
			command.SetErr(&errOut)
			command.SetArgs([]string{participant, "--version", version, "--environment", environment})

			err := command.Execute()

			require.ErrorIs(t, err, test.err)
			assert.Equal(t, 1, httpmock.GetTotalCallCount())
			assert.Empty(t, out.String())
			assert.Empty(t, errOut.String())
		})
	}
}
