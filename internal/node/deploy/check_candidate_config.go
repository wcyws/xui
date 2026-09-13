package deploy

import "github.com/wcyws/xui/internal/node/xray"

// ConfigCheckResult associates an Xray configuration-test result with the
// candidate revision that was tested.
type ConfigCheckResult struct {
	RevisionID string
	TestResult xray.TestResult
}

// CheckCandidateConfig tests a temporary candidate through the existing Xray
// provider without changing the active configuration or policy.
func CheckCandidateConfig(revisionID, binary, configPath string) (ConfigCheckResult, error) {
	testResult, err := xray.TestConfig(binary, configPath)
	return ConfigCheckResult{
		RevisionID: revisionID,
		TestResult: testResult,
	}, err
}
