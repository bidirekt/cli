package components

type ForbiddenError struct{}

func (this ForbiddenError) Error() string {
	return "the API key can't do this — check its permission in the Bidirekt admin (Profile)"
}

func (this ForbiddenError) UserText() string {
	return this.Error()
}
