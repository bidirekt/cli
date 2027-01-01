package reports_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/bidirekt/cli/internal/reports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteValidationFailedPrintsTheReportAndSilencesTheError(t *testing.T) {
	validationFailed := &reports.ValidationFailedError{Message: "contract validation failed", Violations: []reports.Violation{
		{Source: "api.yaml", Text: reports.Phrase{{Plain: "array schema without items at schemas Pets"}}},
	}}
	var errWriter bytes.Buffer

	err := reports.WriteValidationFailed(&errWriter, validationFailed)

	require.ErrorIs(t, err, reports.ErrSilent)
	assert.Equal(t, `contract validation failed
  - api.yaml: array schema without items at schemas Pets
`, errWriter.String())
}

func TestWriteValidationFailedReturnsAnyOtherErrorAsIs(t *testing.T) {
	participantNotFound := errors.New("cannot validate contract on broker: participant not found")
	var errWriter bytes.Buffer

	err := reports.WriteValidationFailed(&errWriter, participantNotFound)

	assert.Same(t, participantNotFound, err)
	assert.Empty(t, errWriter.String())
}

func TestWriteValidationFailedRefusesAViolationWithoutTextBeforePrintingAnything(t *testing.T) {
	validationFailed := &reports.ValidationFailedError{Message: "contract validation failed", Violations: []reports.Violation{
		{Source: "api.yaml", Text: reports.Phrase{{Plain: "array schema without items at schemas Pets"}}},
		{Source: "store.yaml"},
	}}
	var errWriter bytes.Buffer

	err := reports.WriteValidationFailed(&errWriter, validationFailed)

	require.ErrorIs(t, err, reports.ErrBrokerWithoutReportText)
	assert.Empty(t, errWriter.String())
}

func TestWriteCheckPrintsTheDeployableReport(t *testing.T) {
	var writer bytes.Buffer

	err := reports.WriteCheck(&writer, reports.CheckReport{
		Deployable: true,
		Verdict:    reports.Phrase{{Name: "petstore_web"}, {Plain: " 3.0.0 can be deployed to "}, {Name: "production"}},
		Compared:   reports.Phrase{{Plain: "compared with: "}, {Name: "petstore_api"}},
	})

	require.NoError(t, err)
	assert.Equal(t, `petstore_web 3.0.0 can be deployed to production
compared with: petstore_api
`, writer.String())
}

func TestWriteCheckPrintsTheReportAndSilencesTheError(t *testing.T) {
	var writer bytes.Buffer

	err := reports.WriteCheck(&writer, reports.CheckReport{
		Verdict: reports.Phrase{{Name: "petstore_web"}, {Plain: " 2.0.0 cannot be deployed to "}, {Name: "production"}},
		Results: map[string]reports.CounterpartReport{"petstore_reviews": {
			Header:    reports.Phrase{{Name: "petstore_reviews"}},
			Resources: []reports.Resource{{Title: reports.Phrase{{Code: "GET /reviews"}}, Lines: []reports.BreakLine{{Text: reports.Phrase{{Plain: "some_future_reason"}}}}}},
		}},
	})

	require.ErrorIs(t, err, reports.ErrSilent)
	assert.Equal(t, `petstore_web 2.0.0 cannot be deployed to production

petstore_reviews:
  GET /reviews
    - some_future_reason
`, writer.String())
}

func TestWriteCheckRefusesACheckWithoutVerdictBeforePrintingAnything(t *testing.T) {
	for _, deployable := range []bool{true, false} {
		var writer bytes.Buffer

		err := reports.WriteCheck(&writer, reports.CheckReport{Deployable: deployable})

		require.EqualError(t, err, "this bidirekt needs a broker that sends the report text (0.14.0 or later); upgrade the broker")
		assert.Empty(t, writer.String())
	}
}

type closedWriter struct{}

func (this closedWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestReportsThatCannotBeWrittenReturnTheWriteError(t *testing.T) {
	verdict := reports.Phrase{{Plain: "a verdict"}}

	assert.ErrorIs(t, reports.WriteCheck(closedWriter{}, reports.CheckReport{Deployable: true, Verdict: verdict}), io.ErrClosedPipe)
	assert.ErrorIs(t, reports.WriteCheck(closedWriter{}, reports.CheckReport{Verdict: verdict}), io.ErrClosedPipe)
	assert.ErrorIs(t, reports.WriteValidationFailed(closedWriter{}, &reports.ValidationFailedError{Message: "contract validation failed"}), io.ErrClosedPipe)
}
