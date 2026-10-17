package transport

const (
	CodeRawHeaderType  = "transport.raw_header_type_invalid"
	CodeRawHeaderValue = "transport.raw_header_value_invalid"
)

func validateRawFields(raw RawSettings, findings *[]Validation) {
	h := raw.Header
	if h == nil {
		return
	}
	if h.Type == nil || (*h.Type != "none" && *h.Type != "http") {
		*findings = append(*findings, Validation{Code: CodeRawHeaderType, Path: "config.raw.header.type"})
		return
	}
	if *h.Type != "http" {
		return
	}
	if h.Request != nil {
		validateRawHeaders(h.Request.Headers, "config.raw.header.request.headers", findings)
	}
	if h.Response != nil {
		validateRawHeaders(h.Response.Headers, "config.raw.header.response.headers", findings)
	}
}

func validateRawHeaders(headers *map[string][]string, path string, findings *[]Validation) {
	if headers == nil {
		return
	}
	for _, values := range *headers {
		if values == nil {
			*findings = append(*findings, Validation{Code: CodeRawHeaderValue, Path: path})
			return
		}
	}
}
