package integration_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/bidirekt/cli/internal/components"
	"github.com/bidirekt/cli/internal/features/validate_contract"
	"github.com/bidirekt/cli/internal/reports"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateContractCommand(t *testing.T) {
	const (
		brokerURL   = "http://localhost:8080"
		participant = "front"
		environment = "production"
		endpoint    = brokerURL + "/api/contracts/validate"
		content     = "consumes:\n  payments:\n    rest:\n      /payments/*:\n        put:\n          request: Payment\n"
	)

	writeContract := func(t *testing.T) string {
		t.Helper()

		file := filepath.Join(t.TempDir(), "contract.yaml")
		require.NoError(t, os.WriteFile(file, []byte(content), 0o600))

		return file
	}

	runValidate := func(t *testing.T, responder httpmock.Responder, args ...string) (string, string, error) {
		t.Helper()

		httpClient := components.NewHTTPClient()
		httpClient.UseBroker(brokerURL, "")
		httpmock.ActivateNonDefault(httpClient.StdClient())
		t.Cleanup(httpmock.DeactivateAndReset)
		httpmock.RegisterResponder(http.MethodPost, endpoint, responder)

		command := validate_contract.NewValidateCommand(validate_contract.NewValidateContractClient(httpClient))
		var out, errOut bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&errOut)
		command.SetArgs(args)

		err := command.Execute()

		return out.String(), errOut.String(), err
	}

	unexpectedRequest := httpmock.NewErrorResponder(errors.New("unexpected request to the broker"))

	t.Run("compatible verdict posts participant+environment+contracts, prints can be deployed, exits 0", func(t *testing.T) {
		file := writeContract(t)

		var capturedBody []byte
		responder := func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			capturedBody = body
			return httpmock.NewStringResponse(http.StatusOK, `{"message":"contract validated successfully","participant":"front","environment":"production","deployable":true,"verdict":[{"name":"front"},{"plain":" local contract can be deployed to "},{"name":"production"}],"compared":[{"plain":"nothing deployed in "},{"name":"production"},{"plain":" to compare with"}],"results":{}}`), nil
		}

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.NoError(t, err)
		assert.Equal(t, 1, httpmock.GetCallCountInfo()["POST "+endpoint])
		expectedBody, err := json.Marshal(map[string]any{
			"participant": participant,
			"environment": environment,
			"contracts":   []map[string]string{{"source": file, "content": content}},
		})
		require.NoError(t, err)
		assert.JSONEq(t, string(expectedBody), string(capturedBody))
		assert.Equal(t, "front local contract can be deployed to production\nnothing deployed in production to compare with\n", out)
		assert.Empty(t, errOut)
	})

	t.Run("compatible verdict names the counterparts it was compared with, in alphabetical order", func(t *testing.T) {
		file := writeContract(t)

		responseBody := `{
  "message": "contract validated successfully",
  "participant": "front",
  "environment": "production",
  "deployable": true,
  "verdict": [{ "name": "front" }, { "plain": " local contract can be deployed to " }, { "name": "production" }],
  "compared": [{ "plain": "compared with: " }, { "name": "admin" }, { "plain": ", " }, { "name": "site" }],
  "results": {
    "admin": { "deployable": true, "participantVersion": "v2", "header": [{ "name": "admin" }, { "plain": " (v2, deployed)" }], "resources": [], "fields": [] },
    "site": { "deployable": true, "participantVersion": "v4", "header": [{ "name": "site" }, { "plain": " (v4, deployed)" }], "resources": [], "fields": [] }
  }
}`
		responder := httpmock.NewStringResponder(http.StatusOK, responseBody)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.NoError(t, err)
		assert.Equal(t, "front local contract can be deployed to production\ncompared with: admin, site\n", out)
		assert.Empty(t, errOut)
	})

	t.Run("incompatible verdict prints the report on stdout, exits silently non-zero", func(t *testing.T) {
		file := writeContract(t)

		responseBody := `{
  "message": "contract validated successfully",
  "participant": "front",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "front" }, { "plain": " local contract cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "payments": {
      "deployable": false,
      "participantVersion": "v2",
      "header": [{ "name": "payments" }, { "plain": " (v2, deployed)" }],
      "resources": [],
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
		responder := httpmock.NewStringResponder(http.StatusOK, responseBody)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, `front local contract cannot be deployed to production

payments (v2, deployed):
  UpdatePaymentRequest.currency — front doesn't send it, but payments requires it
    → front: send it
    → payments: stop requiring it, then mark it optional there
      · PUT /payments/* request at "$.currency" (payments: UpdatePaymentRequest.currency)
`, out)
		assert.Empty(t, errOut)
	})

	t.Run("a GraphQL counterpart prints like a REST one, exits silently non-zero", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusOK, `{
  "message": "contract validated successfully",
  "participant": "front",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "front" }, { "plain": " local contract cannot be deployed to " }, { "name": "production" }],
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
}`)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, `front local contract cannot be deployed to production

payments (v2, deployed):
  query payment
    - front calls query payment, but payments doesn't provide it
      → front: stop calling it
      → payments: publish it
`, out)
		assert.Empty(t, errOut)
	})

	t.Run("validation failure prints the violation report on stderr, exits silently non-zero", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusBadRequest, `{"message":"contract validation failed","violations":[{"code":"schema.unresolved_name","path":"consumes;payments;rest;/payments/*;put;request","source":"contract.yaml","details":{"schema":"Payment","resource":"consumes payments PUT /payments/* request"},"text":[{"plain":"unresolved schema "},{"code":"\"Payment\""},{"plain":" referenced by consumes payments PUT /payments/* request"}]}]}`)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, "contract validation failed\n"+
			"  - contract.yaml: unresolved schema \"Payment\" referenced by consumes payments PUT /payments/* request\n",
			errOut)
		assert.Empty(t, out)
	})

	t.Run("validation failure with a ref cycle names the schemas of the cycle", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusBadRequest, `{"message":"contract validation failed","violations":[{"code":"schema.ref_cycle","path":"schemas;A","source":"contract.yaml","details":{"schemas":["A","B"]},"text":[{"plain":"schema "},{"code":"\"A\""},{"plain":" only refers to itself through ref (A → B → A): give one of them a type"}]}]}`)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, "contract validation failed\n"+
			"  - contract.yaml: schema \"A\" only refers to itself through ref (A → B → A): give one of them a type\n",
			errOut)
		assert.Empty(t, out)
	})

	t.Run("optional on array items prints where it is and how to fix it", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusBadRequest, `{"message":"contract validation failed","violations":[{"code":"schema.optional_not_allowed","path":"schemas;Pet;properties;tags;items","source":"contract.yaml","details":{"position":"items"},"text":[{"code":"\"optional\""},{"plain":" is not allowed on array items at schemas Pet properties tags items, mark the property that holds the array optional, or use "},{"code":"\"nullable: true\""},{"plain":" for an item that may be null"}]}]}`)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, "contract validation failed\n"+
			"  - contract.yaml: \"optional\" is not allowed on array items at schemas Pet properties tags items, mark the property that holds the array optional, or use \"nullable: true\" for an item that may be null\n",
			errOut)
		assert.Empty(t, out)
	})

	t.Run("property name that confuses the path prints where it is and why", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusBadRequest, `{"message":"contract validation failed","violations":[{"code":"property.name_syntax","path":"schemas;Pet;properties;user.name","source":"contract.yaml","details":{"key":"user.name","error":"must not contain \".\", \"[\", \"]\", \"{\", \"}\" or \";\""},"text":[{"plain":"invalid property name "},{"code":"\"user.name\""},{"plain":" at schemas Pet properties, must not contain "},{"code":"\".\""},{"plain":", "},{"code":"\"[\""},{"plain":", "},{"code":"\"]\""},{"plain":", "},{"code":"\"{\""},{"plain":", "},{"code":"\"}\""},{"plain":" or "},{"code":"\";\""}]}]}`)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", environment)

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, "contract validation failed\n"+
			"  - contract.yaml: invalid property name \"user.name\" at schemas Pet properties, must not contain \".\", \"[\", \"]\", \"{\", \"}\" or \";\"\n",
			errOut)
		assert.Empty(t, out)
	})

	for _, test := range []struct {
		name   string
		status int
		answer string
	}{
		{name: "a check", status: http.StatusOK, answer: `{"message":"contract validated successfully","participant":"front","environment":"production","deployable":true,"results":{}}`},
		{name: "a violation", status: http.StatusBadRequest, answer: `{"message":"contract validation failed","violations":[{"code":"schema.ref_cycle","path":"schemas;A","source":"contract.yaml","details":{"schemas":["A","B"]}}]}`},
	} {
		t.Run(test.name+" of a broker that sends no report text is refused, printing nothing", func(t *testing.T) {
			file := writeContract(t)

			out, errOut, err := runValidate(t, httpmock.NewStringResponder(test.status, test.answer), file, "--participant", participant, "--environment", environment)

			require.EqualError(t, err, "this bidirekt needs a broker that sends the report text (0.14.0 or later); upgrade the broker")
			assert.NotErrorIs(t, err, reports.ErrSilent)
			assert.Empty(t, out)
			assert.Empty(t, errOut)
		})
	}

	t.Run("unknown participant suggests creating it with create-participant", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusNotFound, `{"message":"participant not found"}`)

		out, errOut, err := runValidate(t, responder, file, "--participant", "ghost", "--environment", environment)

		require.Error(t, err)
		assert.NotErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, `participant "ghost" not found → create it with: bidirekt create-participant ghost`, err.Error())
		assert.Empty(t, out)
		assert.Empty(t, errOut)
	})

	t.Run("unknown environment returns the broker message as the error", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusNotFound, `{"message":"environment not found"}`)

		out, errOut, err := runValidate(t, responder, file, "--participant", participant, "--environment", "nowhere")

		require.Error(t, err)
		assert.NotErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, "cannot validate contract on broker: environment not found", err.Error())
		assert.Empty(t, out)
		assert.Empty(t, errOut)
	})

	t.Run("unsupported extension fails before any request", func(t *testing.T) {
		notes := filepath.Join(t.TempDir(), "notes.txt")
		require.NoError(t, os.WriteFile(notes, []byte("not a contract"), 0o600))

		_, _, err := runValidate(t, unexpectedRequest, notes, "--participant", participant, "--environment", environment)

		require.Error(t, err)
		assert.Equal(t, `unsupported contract file extension: "`+notes+`"`, err.Error())
		assert.Zero(t, httpmock.GetTotalCallCount())
	})

	t.Run("only --participant fails before any request", func(t *testing.T) {
		file := writeContract(t)

		_, _, err := runValidate(t, unexpectedRequest, file, "--participant", participant)

		require.Error(t, err)
		assert.Equal(t, "if any flags in the group [participant environment] are set they must all be set; missing [environment]", err.Error())
		assert.Zero(t, httpmock.GetTotalCallCount())
	})

	t.Run("no flags posts only the contracts, prints that the contract is valid, exits 0", func(t *testing.T) {
		file := writeContract(t)

		var capturedBody []byte
		responder := func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			capturedBody = body
			return httpmock.NewStringResponse(http.StatusOK, `{"message":"contract validated successfully"}`), nil
		}

		out, errOut, err := runValidate(t, responder, file)

		require.NoError(t, err)
		assert.Equal(t, 1, httpmock.GetCallCountInfo()["POST "+endpoint])
		expectedBody, err := json.Marshal(map[string]any{
			"contracts": []map[string]string{{"source": file, "content": content}},
		})
		require.NoError(t, err)
		assert.JSONEq(t, string(expectedBody), string(capturedBody))
		assert.Equal(t, "contract is valid; add --participant and --environment to compare it with what is deployed\n", out)
		assert.Empty(t, errOut)
	})

	t.Run("an OpenAPI json file in the contracts folder is sent verbatim", func(t *testing.T) {
		t.Chdir(t.TempDir())
		require.NoError(t, os.MkdirAll("contracts", 0o700))
		const openAPIContent = `{"openapi":"3.1.0","paths":{"/pets":{"get":{"responses":{"200":{"description":"ok"}}}}}}`
		openAPI := filepath.Join("contracts", "openapi.json")
		require.NoError(t, os.WriteFile(openAPI, []byte(openAPIContent), 0o600))

		var capturedBody []byte
		responder := func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			capturedBody = body
			return httpmock.NewStringResponse(http.StatusOK, `{"message":"contract validated successfully"}`), nil
		}

		_, errOut, err := runValidate(t, responder, openAPI)

		require.NoError(t, err)
		expectedBody, err := json.Marshal(map[string]any{
			"contracts": []map[string]string{{"source": openAPI, "content": openAPIContent}},
		})
		require.NoError(t, err)
		assert.JSONEq(t, string(expectedBody), string(capturedBody))
		assert.Empty(t, errOut)
	})

	t.Run("no flags and a validation failure prints the violation report on stderr, exits silently non-zero", func(t *testing.T) {
		file := writeContract(t)

		responder := httpmock.NewStringResponder(http.StatusBadRequest, `{"message":"contract validation failed","violations":[{"code":"schema.unresolved_name","path":"consumes;payments;rest;/payments/*;put;request","source":"contract.yaml","details":{"schema":"Payment","resource":"consumes payments PUT /payments/* request"},"text":[{"plain":"unresolved schema "},{"code":"\"Payment\""},{"plain":" referenced by consumes payments PUT /payments/* request"}]}]}`)

		out, errOut, err := runValidate(t, responder, file)

		require.ErrorIs(t, err, reports.ErrSilent)
		assert.Equal(t, "contract validation failed\n"+
			"  - contract.yaml: unresolved schema \"Payment\" referenced by consumes payments PUT /payments/* request\n",
			errOut)
		assert.Empty(t, out)
	})
}
