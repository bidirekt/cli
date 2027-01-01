package integration_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/bidirekt/cli/internal/components"
	"github.com/bidirekt/cli/internal/features/can_i_deploy"
	"github.com/bidirekt/cli/internal/reports"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanIDeployCommandRemovedResourceStillConsumed(t *testing.T) {
	const (
		brokerURL   = "http://localhost:8080"
		participant = "orders_api"
		version     = "v2"
		environment = "production"
		endpoint    = brokerURL + "/api/can-i-deploy"
	)

	httpClient := components.NewHTTPClient()
	httpClient.UseBroker(brokerURL, "")
	httpmock.ActivateNonDefault(httpClient.StdClient())
	defer httpmock.DeactivateAndReset()

	responseBody := `{
  "message": "contract checked successfully",
  "participant": "orders_api",
  "version": "v2",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "orders_api" }, { "plain": " v2 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "orders_web": {
      "deployable": false,
      "participantVersion": "v7",
      "header": [{ "name": "orders_web" }, { "plain": " (v7, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "GET", "path": "/users" },
          "title": [{ "code": "GET /users" }],
          "lines": [
            {
              "text": [{ "name": "orders_api" }, { "plain": " removed " }, { "code": "GET /users" }, { "plain": ", but " }, { "name": "orders_web" }, { "plain": " still calls it" }],
              "causes": [],
              "fixes": [
                { "participant": "orders_api", "beingDeployed": true, "action": "keep it until orders_web stops calling it" },
                { "participant": "orders_web", "beingDeployed": false, "action": "stop calling it" }
              ],
              "graph": null,
              "breaks": [{ "reason": "provider_resource_removed_but_still_consumed", "role": "provider" }]
            }
          ],
          "interactions": []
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

	require.ErrorIs(t, err, reports.ErrSilent)
	assert.Equal(t, `orders_api v2 cannot be deployed to production

orders_web (v7, deployed):
  GET /users
    - orders_api removed GET /users, but orders_web still calls it
      → orders_api: keep it until orders_web stops calling it
      → orders_web: stop calling it
`, out.String())
	assert.NotContains(t, errOut.String(), "Error:")
}
