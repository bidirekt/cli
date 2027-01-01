package reports

import "errors"

var ErrBrokerWithoutReportText = errors.New("this bidirekt needs a broker that sends the report text (0.14.0 or later); upgrade the broker")
