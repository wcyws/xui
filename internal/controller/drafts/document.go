package drafts

import "encoding/json"

// DocumentSchemaVersion identifies the persisted Draft document schema. It is
// independent from the PM05 Neutral IR schema version.
const DocumentSchemaVersion = "xui-draft/v1"

// Document is the typed persisted editable configuration for one Node.
type Document struct {
	SchemaVersion string           `json:"schema_version"`
	Inbounds      []InboundConfig  `json:"inbounds"`
	Outbounds     []OutboundConfig `json:"outbounds"`
	Core          CoreMetadata     `json:"core"`
	RawPatch      RawPatch         `json:"raw_patch"`
}

// EmptyDocument returns the explicit unconfigured Draft state. JSON null is
// represented in RawPatch.Value so a newly created Draft is equal to its
// persisted and decoded form.
func EmptyDocument() Document {
	return Document{
		SchemaVersion: DocumentSchemaVersion,
		Inbounds:      make([]InboundConfig, 0),
		Outbounds:     make([]OutboundConfig, 0),
		RawPatch: RawPatch{
			Value: json.RawMessage("null"),
		},
	}
}
