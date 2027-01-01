package reports_test

import (
	"bytes"
	"testing"

	"github.com/bidirekt/cli/internal/paint"
	"github.com/bidirekt/cli/internal/reports"
	"github.com/stretchr/testify/assert"
)

func TestFormatValidationFailedReportPrintsEachViolationAfterItsSource(t *testing.T) {
	report := reports.FormatValidationFailedReport(paint.For(&bytes.Buffer{}), "contract validation failed", []reports.Violation{
		{Source: "api.yaml", Text: reports.Phrase{{Code: `"members"`}, {Plain: " is empty at schemas Order properties payment: list at least one member"}}},
		{Source: "store.yaml", Text: reports.Phrase{{Plain: "array schema without items at schemas Pets"}}},
	})

	assert.Equal(t, `contract validation failed
  - api.yaml: "members" is empty at schemas Order properties payment: list at least one member
  - store.yaml: array schema without items at schemas Pets
`, report)
}

func TestFormatValidationFailedReportOmitsTheSourceWhenEmpty(t *testing.T) {
	report := reports.FormatValidationFailedReport(paint.For(&bytes.Buffer{}), "contract validation failed", []reports.Violation{
		{Text: reports.Phrase{{Plain: "array schema without items at schemas Pets"}}},
	})

	assert.Equal(t, `contract validation failed
  - array schema without items at schemas Pets
`, report)
}

func TestFormatValidationFailedReportPaintsTheHeadlineRed(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")

	report := reports.FormatValidationFailedReport(paint.For(&bytes.Buffer{}), "contract validation failed", []reports.Violation{
		{Source: "api.yaml", Text: reports.Phrase{{Plain: "array schema without items at schemas Pets"}}},
	})

	assert.Equal(t, "\x1b[31mcontract validation failed\x1b[0m\n  - api.yaml: array schema without items at schemas Pets\n", report)
}
