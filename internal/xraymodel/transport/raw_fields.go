package transport

import "slices"

// CloneRawSettings detaches every mutable RAW value while preserving nil containers.
func CloneRawSettings(raw RawSettings) RawSettings {
	raw.AcceptProxyProtocol = cloneXHTTPValue(raw.AcceptProxyProtocol)
	if raw.Header != nil {
		h := *raw.Header
		h.Type = cloneXHTTPValue(h.Type)
		if h.Request != nil {
			r := *h.Request
			r.Version = cloneXHTTPValue(r.Version)
			r.Method = cloneXHTTPValue(r.Method)
			if r.Path != nil {
				paths := slices.Clone(*r.Path)
				r.Path = &paths
			}
			r.Headers = cloneRawHeaders(r.Headers)
			h.Request = &r
		}
		if h.Response != nil {
			r := *h.Response
			r.Version = cloneXHTTPValue(r.Version)
			r.Status = cloneXHTTPValue(r.Status)
			r.Reason = cloneXHTTPValue(r.Reason)
			r.Headers = cloneRawHeaders(r.Headers)
			h.Response = &r
		}
		raw.Header = &h
	}
	return raw
}

func cloneRawHeaders(headers *map[string][]string) *map[string][]string {
	if headers == nil {
		return nil
	}
	var result map[string][]string
	if *headers != nil {
		result = make(map[string][]string, len(*headers))
		for name, values := range *headers {
			result[name] = slices.Clone(values)
		}
	}
	return &result
}
