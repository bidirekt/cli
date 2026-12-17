package rest

import (
	"fmt"
	"strings"

	"github.com/bidirekt/cli/internal/reports"
)

func (this Plugin) ViolationLine(violation reports.Violation) (headline, explanation string, known bool) {
	details := violation.Details
	pathAt := reports.At(reports.Location(violation.Path, ""))

	switch violation.Code {
	case "endpoint.syntax":
		headline = fmt.Sprintf("invalid endpoint %q%s", details["key"], endpointOwner(violation.Path, details["key"]))
		if suggestion := details["suggestion"]; suggestion != "" {
			return headline, fmt.Sprintf("write %q (%s)", suggestion, details["error"]), true
		}
		return headline, details["error"], true
	case "status.out_of_range":
		return fmt.Sprintf("invalid status code %q%s", details["key"], reports.At(reports.Location(violation.Path, details["key"]))), details["error"], true
	case "openapi.swagger_unsupported":
		return fmt.Sprintf("Swagger %s is not supported: convert it to OpenAPI 3.x", details["version"]), "", true
	case "openapi.version_unsupported":
		return fmt.Sprintf("OpenAPI %s is not supported: use 3.0, 3.1 or 3.2", details["version"]), "", true
	case "openapi.document_duplicate":
		return fmt.Sprintf("a second OpenAPI document, the first is %s: send one per publish", details["declaredIn"]), "", true
	case "openapi.ref_external":
		return fmt.Sprintf(`"$ref: %s" points outside the document%s: bundle it first (redocly bundle)`, details["ref"], pathAt), "", true
	case "openapi.ref_unresolved":
		return fmt.Sprintf(`"$ref: %s" points to nothing%s`, details["ref"], pathAt), "", true
	case "openapi.endpoint_segment":
		return fmt.Sprintf("path %q has segment %q, which is neither text nor a whole {parameter}", details["endpoint"], details["segment"]), "", true
	case "openapi.allof_conflict":
		types := strings.Join(violation.ListDetails["types"], " and ")
		if property := details["property"]; property != "" {
			return fmt.Sprintf("allOf declares %s as %s%s", reports.Quoted(property), types, pathAt), "", true
		}
		return fmt.Sprintf("allOf declares %s%s", types, pathAt), "", true
	case "openapi.allof_too_complex":
		return fmt.Sprintf("allOf intersections grow without bound%s: simplify the recursive allOf", pathAt), "", true
	case "openapi.provides_rest_conflict":
		return fmt.Sprintf("provides.rest conflicts with the OpenAPI %s, which is this provider's REST contract", details["openapi"]), "", true
	default:
		return "", "", false
	}
}

func endpointOwner(path, key string) string {
	owner, isRest := strings.CutSuffix(path, ";rest;"+key)
	service, isConsumes := strings.CutPrefix(owner, "consumes;")

	switch {
	case isRest && owner == "provides":
		return " in provides"
	case isRest && isConsumes && service != "" && !strings.Contains(service, ";"):
		return " in consumes " + service
	default:
		return reports.At(reports.Location(path, key))
	}
}
