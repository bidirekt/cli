package reports_test

import (
	"bytes"
	"testing"

	"github.com/bidirekt/cli/internal/paint"
	"github.com/bidirekt/cli/internal/reports"
	"github.com/stretchr/testify/assert"
)

func TestFormatSyntaxValidReportSaysTheContractIsValidAndHowToCompareIt(t *testing.T) {
	report := reports.FormatSyntaxValidReport(paint.For(&bytes.Buffer{}))

	assert.Equal(t, "contract is valid; add --participant and --environment to compare it with what is deployed\n", report)
}

func TestFormatSyntaxValidReportPaintsTheLineGreen(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")

	report := reports.FormatSyntaxValidReport(paint.For(&bytes.Buffer{}))

	assert.Equal(t, "\x1b[32mcontract is valid; add --participant and --environment to compare it with what is deployed\x1b[0m\n", report)
}
