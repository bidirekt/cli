package reports

import (
	"strings"

	"github.com/bidirekt/cli/internal/paint"
)

type Violation struct {
	Source string `json:"source"`
	Text   Phrase `json:"text"`
}

func FormatValidationFailedReport(brush paint.Brush, message string, violations []Violation) string {
	var report strings.Builder
	report.WriteString(brush.Red(message) + "\n")

	for _, violation := range violations {
		report.WriteString("  - ")
		if violation.Source != "" {
			report.WriteString(violation.Source + ": ")
		}
		report.WriteString(violation.Text.String() + "\n")
	}

	return report.String()
}
