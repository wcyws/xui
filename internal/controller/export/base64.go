package export

import "encoding/base64"

// ExportBase64 wraps the complete original raw artifact and preserves its rows.
func ExportBase64(endpoints []PreparedEndpoint) (ExportResult, error) {
	result, err := ExportRawLinks(endpoints)
	if err != nil {
		return ExportResult{}, err
	}
	if result.Artifact != nil {
		result.Artifact.Filename = "xui-subscription-base64.txt"
		result.Artifact.Content = base64.StdEncoding.EncodeToString([]byte(result.Artifact.Content))
	}
	return result, nil
}
