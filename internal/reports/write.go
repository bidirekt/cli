package reports

import (
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/bidirekt/cli/internal/paint"
)

func WriteValidationFailed(errWriter io.Writer, err error) error {
	var validationFailed *ValidationFailedError
	if !errors.As(err, &validationFailed) {
		return err
	}

	if slices.ContainsFunc(validationFailed.Violations, func(violation Violation) bool { return len(violation.Text) == 0 }) {
		return ErrBrokerWithoutReportText
	}

	if _, err := fmt.Fprint(errWriter, FormatValidationFailedReport(paint.For(errWriter), validationFailed.Message, validationFailed.Violations)); err != nil {
		return err
	}

	return ErrSilent
}

func WriteCheck(writer io.Writer, check CheckReport) error {
	if len(check.Verdict) == 0 {
		return ErrBrokerWithoutReportText
	}

	if !check.Deployable {
		if _, err := fmt.Fprint(writer, FormatNotDeployableReport(paint.For(writer), check)); err != nil {
			return err
		}

		return ErrSilent
	}

	_, err := fmt.Fprint(writer, FormatDeployableReport(paint.For(writer), check))
	return err
}
