package validate_contract

import (
	"github.com/bidirekt/cli/internal/contractfiles"
	"github.com/bidirekt/cli/internal/reports"
)

const participantNotFound = "participant not found"

type ValidateContractRequestBody struct {
	Participant string                       `json:"participant,omitempty"`
	Environment string                       `json:"environment,omitempty"`
	Contracts   []contractfiles.ContractFile `json:"contracts"`
}

type ValidateContractResponseBody struct {
	Message    string              `json:"message"`
	Violations []reports.Violation `json:"violations"`
	reports.CheckReport
}
