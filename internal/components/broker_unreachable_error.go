package components

type BrokerUnreachableError struct {
	BrokerURL string
	Origin    string
	Cause     error
}

func (this BrokerUnreachableError) Error() string {
	return "cannot reach the broker at " + this.BrokerURL + " (" + this.Origin + "): " + this.Cause.Error()
}

func (this BrokerUnreachableError) UserText() string {
	return this.Error()
}

func (this BrokerUnreachableError) Unwrap() error {
	return this.Cause
}
