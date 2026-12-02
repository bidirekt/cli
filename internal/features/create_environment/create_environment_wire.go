package create_environment

type CreateEnvironmentRequestBody struct {
	Environment string `json:"environment"`
	After       string `json:"after,omitempty"`
}

type CreateEnvironmentResponseBody struct {
	Message string `json:"message"`
}
