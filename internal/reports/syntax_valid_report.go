package reports

import "github.com/bidirekt/cli/internal/paint"

func FormatSyntaxValidReport(brush paint.Brush) string {
	return brush.Green("contract is valid; add --participant and --environment to compare it with what is deployed") + "\n"
}
