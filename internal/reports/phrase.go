package reports

import "strings"

type Phrase []Segment

// The broker sends each segment with exactly one of these keys.
type Segment struct {
	Name  string `json:"name"`
	Code  string `json:"code"`
	Plain string `json:"plain"`
}

func (this Phrase) String() string {
	var text strings.Builder
	for _, segment := range this {
		text.WriteString(segment.Name + segment.Code + segment.Plain)
	}
	return text.String()
}
