package export

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func (s *Service) ExportAllClients(ctx context.Context, request ExportAllClientsRequest) (ExportAllClientsResult, error) {
	if len(request.Clients) == 0 {
		return ExportAllClientsResult{}, derrors.Invalid("select at least one Client", "ExportAllClients")
	}
	seen := make(map[string]bool, len(request.Clients))
	for _, input := range request.Clients {
		if seen[input.ClientID] {
			return ExportAllClientsResult{}, derrors.Invalid("each Client must occur once", "ExportAllClients")
		}
		seen[input.ClientID] = true
		if input.Source == "" {
			input.Source = "applied"
		}
		if err := validateRequest(input); err != nil {
			return ExportAllClientsResult{}, err
		}
	}
	result := ExportAllClientsResult{Clients: make([]ClientExport, 0, len(request.Clients))}
	complete := true
	for i, input := range request.Clients {
		value, err := s.ExportStaticSubscription(ctx, input)
		if err != nil {
			return ExportAllClientsResult{}, err
		}
		entry := ClientExport{ClientID: input.ClientID, Result: value}
		if value.Artifact == nil {
			complete = false
		} else {
			name := fmt.Sprintf("client-%04d/%s", i+1, value.Artifact.Filename)
			entry.EntryName = &name
		}
		result.Clients = append(result.Clients, entry)
	}
	if !complete {
		return result, nil
	}
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, client := range result.Clients {
		entry, err := writer.Create(*client.EntryName)
		if err != nil {
			return ExportAllClientsResult{}, err
		}
		if _, err := entry.Write([]byte(client.Result.Artifact.Content)); err != nil {
			return ExportAllClientsResult{}, err
		}
	}
	if err := writer.Close(); err != nil {
		return ExportAllClientsResult{}, err
	}
	result.Artifact = &ZIPArtifact{Filename: "xui-all-clients.zip", MediaType: "application/zip", Encoding: "base64", Content: base64.StdEncoding.EncodeToString(buffer.Bytes())}
	return result, nil
}
