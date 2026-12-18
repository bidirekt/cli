package rest_test

import (
	"bytes"
	"testing"

	"github.com/bidirekt/cli/internal/paint"
	"github.com/bidirekt/cli/internal/reports"
	"github.com/bidirekt/cli/internal/reports/protocols/rest"
	"github.com/stretchr/testify/assert"
)

func TestFormatValidationFailedReportRendersTheRestCodes(t *testing.T) {
	modules := []reports.Module{rest.Module()}

	report := reports.FormatValidationFailedReport(paint.For(&bytes.Buffer{}), "contract validation failed", []reports.Violation{
		{Code: "endpoint.syntax", Path: "provides;rest;/users/{userId}", Source: "api.yaml", Details: map[string]string{"key": "/users/{userId}", "error": "dynamic path segments must use *"}},
		{Code: "status.out_of_range", Path: "provides;rest;/pets;get;responses;999", Source: "api.yaml", Details: map[string]string{"key": "999", "error": "must be between 100 and 599"}},
		{Code: "openapi.ref_unresolved", Path: "paths;/pets;get;responses;200;content;application/json;schema", Source: "openapi.json", Details: map[string]string{"ref": "#/components/schemas/Pets"}},
	}, modules)

	assert.Equal(t, `contract validation failed
  - api.yaml: invalid endpoint "/users/{userId}" in provides, dynamic path segments must use *
  - api.yaml: invalid status code "999" at provides rest /pets get responses, must be between 100 and 599
  - openapi.json: "$ref: #/components/schemas/Pets" points to nothing at paths /pets get responses 200 content application/json schema
`, report)
}

func TestFormatViolationLine(t *testing.T) {
	modules := []reports.Module{rest.Module()}

	t.Run("endpoint.syntax", func(t *testing.T) {
		headline, explanation := reports.FormatViolationLine(reports.Violation{
			Code:    "endpoint.syntax",
			Path:    "provides;rest;/users/{userId}",
			Source:  "api.yaml",
			Details: map[string]string{"key": "/users/{userId}", "error": "dynamic path segments must use *"},
		}, modules)

		assert.Equal(t, `invalid endpoint "/users/{userId}" in provides`, headline)
		assert.Equal(t, `dynamic path segments must use *`, explanation)
	})

	t.Run("endpoint.syntax with a suggestion shows the corrected path", func(t *testing.T) {
		headline, explanation := reports.FormatViolationLine(reports.Violation{
			Code:    "endpoint.syntax",
			Path:    "provides;rest;/adoptions/{petId}",
			Source:  "contracts/generated.yaml",
			Details: map[string]string{"key": "/adoptions/{petId}", "error": "dynamic path segments must use *", "suggestion": "/adoptions/*"},
		}, modules)

		assert.Equal(t, `invalid endpoint "/adoptions/{petId}" in provides`, headline)
		assert.Equal(t, `write "/adoptions/*" (dynamic path segments must use *)`, explanation)
	})

	t.Run("endpoint.syntax without a suggestion keeps the broker error", func(t *testing.T) {
		headline, explanation := reports.FormatViolationLine(reports.Violation{
			Code:    "endpoint.syntax",
			Path:    "provides;rest;/pets/p*",
			Source:  "api.yaml",
			Details: map[string]string{"key": "/pets/p*", "error": "dynamic path segments must use *"},
		}, modules)

		assert.Equal(t, `invalid endpoint "/pets/p*" in provides`, headline)
		assert.Equal(t, `dynamic path segments must use *`, explanation)
	})

	t.Run("endpoint.syntax under consumes names the service", func(t *testing.T) {
		headline, explanation := reports.FormatViolationLine(reports.Violation{
			Code:    "endpoint.syntax",
			Path:    "consumes;petstore;rest;/adoptions/{petId}",
			Source:  "api.yaml",
			Details: map[string]string{"key": "/adoptions/{petId}", "error": "dynamic path segments must use *", "suggestion": "/adoptions/*"},
		}, modules)

		assert.Equal(t, `invalid endpoint "/adoptions/{petId}" in consumes petstore`, headline)
		assert.Equal(t, `write "/adoptions/*" (dynamic path segments must use *)`, explanation)
	})

	t.Run("endpoint.syntax at an unexpected path falls back to the full location", func(t *testing.T) {
		headline, explanation := reports.FormatViolationLine(reports.Violation{
			Code:    "endpoint.syntax",
			Path:    "provides;graphql;/pets/{petId}",
			Source:  "api.yaml",
			Details: map[string]string{"key": "/pets/{petId}", "error": "dynamic path segments must use *"},
		}, modules)

		assert.Equal(t, `invalid endpoint "/pets/{petId}" at provides graphql`, headline)
		assert.Equal(t, `dynamic path segments must use *`, explanation)
	})

	t.Run("status.out_of_range", func(t *testing.T) {
		headline, explanation := reports.FormatViolationLine(reports.Violation{
			Code:    "status.out_of_range",
			Path:    "provides;rest;/pets;get;responses;999",
			Source:  "api.yaml",
			Details: map[string]string{"key": "999", "error": "must be between 100 and 599"},
		}, modules)

		assert.Equal(t, `invalid status code "999" at provides rest /pets get responses`, headline)
		assert.Equal(t, `must be between 100 and 599`, explanation)
	})
}

func TestFormatViolationLineForOpenAPICodes(t *testing.T) {
	modules := []reports.Module{rest.Module()}

	for _, test := range []struct {
		name      string
		violation reports.Violation
		headline  string
	}{
		{
			name:      "openapi.swagger_unsupported",
			violation: reports.Violation{Code: "openapi.swagger_unsupported", Path: "swagger", Source: "openapi.yaml", Details: map[string]string{"version": "2.0"}},
			headline:  `Swagger 2.0 is not supported: convert it to OpenAPI 3.x`,
		},
		{
			name:      "openapi.version_unsupported",
			violation: reports.Violation{Code: "openapi.version_unsupported", Path: "openapi", Source: "openapi.yaml", Details: map[string]string{"version": "4.0"}},
			headline:  `OpenAPI 4.0 is not supported: use 3.0, 3.1 or 3.2`,
		},
		{
			name:      "openapi.document_duplicate",
			violation: reports.Violation{Code: "openapi.document_duplicate", Path: "", Source: "contracts/v2.json", Details: map[string]string{"declaredIn": "contracts/v1.json"}},
			headline:  `a second OpenAPI document, the first is contracts/v1.json: send one per publish`,
		},
		{
			name: "openapi.ref_external",
			violation: reports.Violation{Code: "openapi.ref_external", Path: "paths;/pets;get;responses;200;content;application/json;schema", Source: "openapi.yaml",
				Details: map[string]string{"ref": "./schemas/pet.yaml"}},
			headline: `"$ref: ./schemas/pet.yaml" points outside the document at paths /pets get responses 200 content application/json schema: bundle it first (redocly bundle)`,
		},
		{
			name: "openapi.ref_unresolved",
			violation: reports.Violation{Code: "openapi.ref_unresolved", Path: "components;schemas;Pet;properties;owner", Source: "openapi.yaml",
				Details: map[string]string{"ref": "#/components/schemas/Owner"}},
			headline: `"$ref: #/components/schemas/Owner" points to nothing at components schemas Pet properties owner`,
		},
		{
			name: "openapi.endpoint_segment",
			violation: reports.Violation{Code: "openapi.endpoint_segment", Path: "paths;/pets/{name}.json", Source: "openapi.yaml",
				Details: map[string]string{"endpoint": "/pets/{name}.json", "segment": "{name}.json"}},
			headline: `path "/pets/{name}.json" has segment "{name}.json", which is neither text nor a whole {parameter}`,
		},
		{
			name: "openapi.allof_conflict",
			violation: reports.Violation{Code: "openapi.allof_conflict", Path: "components;schemas;Dog", Source: "openapi.yaml",
				Details: map[string]string{"property": "id"}, ListDetails: map[string][]string{"types": {"string", "integer"}}},
			headline: `allOf declares "id" as string and integer at components schemas Dog`,
		},
		{
			name: "openapi.allof_conflict without property",
			violation: reports.Violation{Code: "openapi.allof_conflict", Path: "components;schemas;Dog", Source: "openapi.yaml",
				Details: map[string]string{"property": ""}, ListDetails: map[string][]string{"types": {"string", "integer"}}},
			headline: `allOf declares string and integer at components schemas Dog`,
		},
		{
			name: "openapi.allof_conflict with reserved characters in the property",
			violation: reports.Violation{Code: "openapi.allof_conflict", Path: "components;schemas;Dog", Source: "openapi.yaml",
				Details: map[string]string{"property": `owner.["a.b"]`}, ListDetails: map[string][]string{"types": {"string", "integer"}}},
			headline: `allOf declares "owner.["a.b"]" as string and integer at components schemas Dog`,
		},
		{
			name:      "openapi.allof_too_complex",
			violation: reports.Violation{Code: "openapi.allof_too_complex", Path: "components;schemas;A1;properties;q;allOf", Source: "openapi.yaml"},
			headline:  `allOf intersections grow without bound at components schemas A1 properties q allOf: simplify the recursive allOf`,
		},
		{
			name: "openapi.provides_rest_conflict",
			violation: reports.Violation{Code: "openapi.provides_rest_conflict", Path: "provides;rest", Source: "contracts/api.yaml",
				Details: map[string]string{"openapi": "contracts/openapi.json"}},
			headline: `provides.rest conflicts with the OpenAPI contracts/openapi.json, which is this provider's REST contract`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			headline, explanation := reports.FormatViolationLine(test.violation, modules)

			assert.Equal(t, test.headline, headline)
			assert.Empty(t, explanation)
		})
	}
}
