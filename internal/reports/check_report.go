package reports

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bidirekt/cli/internal/paint"
)

type CheckReport struct {
	Deployable bool                         `json:"deployable"`
	Verdict    Phrase                       `json:"verdict"`
	Compared   Phrase                       `json:"compared"`
	Results    map[string]CounterpartReport `json:"results"`
}

type CounterpartReport struct {
	Deployable bool         `json:"deployable"`
	Header     Phrase       `json:"header"`
	Resources  []Resource   `json:"resources"`
	Fields     []FieldBlock `json:"fields"`
}

type Resource struct {
	Title        Phrase        `json:"title"`
	Lines        []BreakLine   `json:"lines"`
	Interactions []Interaction `json:"interactions"`
}

type Interaction struct {
	Name  string      `json:"interaction"`
	Lines []BreakLine `json:"lines"`
}

type BreakLine struct {
	Text   Phrase   `json:"text"`
	Causes []Phrase `json:"causes"`
	Fixes  []Fix    `json:"fixes"`
	Graph  string   `json:"graph"`
}

type FieldBlock struct {
	Field  Phrase  `json:"field"`
	Text   Phrase  `json:"text"`
	Fixes  []Fix   `json:"fixes"`
	Places []Place `json:"places"`
	Graph  string  `json:"graph"`
}

type Place struct {
	At Phrase `json:"at"`
}

type Fix struct {
	Participant string `json:"participant"`
	Action      string `json:"action"`
}

func FormatDeployableReport(brush paint.Brush, check CheckReport) string {
	return brush.Green(check.Verdict.String()) + "\n" + check.Compared.String() + "\n"
}

func FormatNotDeployableReport(brush paint.Brush, check CheckReport) string {
	var report strings.Builder
	report.WriteString(brush.Red(check.Verdict.String()) + "\n")

	for _, name := range slices.Sorted(maps.Keys(check.Results)) {
		if counterpart := check.Results[name]; !counterpart.Deployable {
			writeCounterpart(&report, counterpart)
		}
	}

	return report.String()
}

func writeCounterpart(report *strings.Builder, counterpart CounterpartReport) {
	fmt.Fprintf(report, "\n%s:\n", counterpart.Header)

	for _, resource := range counterpart.Resources {
		fmt.Fprintf(report, "  %s\n", resource.Title)
		writeBreakLines(report, "    ", resource.Lines)
		for _, interaction := range resource.Interactions {
			fmt.Fprintf(report, "    %s:\n", interaction.Name)
			writeBreakLines(report, "      ", interaction.Lines)
		}
	}

	for _, block := range counterpart.Fields {
		writeFieldBlock(report, block)
	}
}

func writeBreakLines(report *strings.Builder, indent string, lines []BreakLine) {
	for _, line := range lines {
		fmt.Fprintf(report, "%s- %s\n", indent, line.Text)
		for _, cause := range line.Causes {
			fmt.Fprintf(report, "%s  %s\n", indent, cause)
		}
		writeFixes(report, indent+"  ", line.Fixes)
		writeDeployedGraph(report, indent+"  ", line.Graph)
	}
}

func writeFieldBlock(report *strings.Builder, block FieldBlock) {
	fmt.Fprintf(report, "  %s — %s", block.Field, block.Text)
	if len(block.Places) > 1 {
		fmt.Fprintf(report, " (%d places)", len(block.Places))
	}
	report.WriteString("\n")

	writeFixes(report, "    ", block.Fixes)
	for _, place := range block.Places {
		fmt.Fprintf(report, "      · %s\n", place.At)
	}
	writeDeployedGraph(report, "    ", block.Graph)
}

func writeFixes(report *strings.Builder, indent string, fixes []Fix) {
	for _, fix := range fixes {
		fmt.Fprintf(report, "%s→ %s: %s\n", indent, fix.Participant, fix.Action)
	}
}

func writeDeployedGraph(report *strings.Builder, indent, graph string) {
	if graph != "" {
		fmt.Fprintf(report, "%sdeployed graph: /graphs/%s\n", indent, graph)
	}
}
