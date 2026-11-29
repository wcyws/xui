package export

import (
	"context"
	"strings"
)

func (s *Service) ExportStaticSubscription(ctx context.Context, r ExportRequest) (ExportResult, error) {
	if r.Source == "" {
		r.Source = "applied"
	}
	if err := validateRequest(r); err != nil {
		return ExportResult{}, err
	}
	endpoints, err := s.BuildClientEndpoints(ctx, r)
	if err != nil {
		return ExportResult{}, err
	}
	var rendered ExportResult
	if r.Format == "base64" {
		rendered, err = ExportBase64(endpoints)
	} else if r.Format == "xray_json" {
		rendered, err = ExportXrayClientJSON(endpoints, *r.LocalSOCKSPort)
	} else {
		rendered, err = ExportRawLinks(endpoints)
	}
	if err != nil {
		return ExportResult{}, err
	}
	return PreviewExport(rendered), nil
}

// ExportProxyProbe projects the selected applied source with fresh runtime
// confirmation and uses the same native Xray renderer as static export.
func (s *Service) ExportProxyProbe(ctx context.Context, r ExportRequest, reader RuntimeConfirmationReader) (ExportResult, error) {
	r.Source, r.Format = "applied", "xray_json"
	if err := validateRequest(r); err != nil {
		return ExportResult{}, err
	}
	endpoints, err := s.buildClientEndpoints(ctx, r, reader.ReadRuntimeConfirmation)
	if err != nil {
		return ExportResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return ExportResult{Rows: []Row{endpoints[0].Row}}, err
	}
	return ExportXrayClientJSON(endpoints, *r.LocalSOCKSPort)
}

func ExportRawLinks(endpoints []PreparedEndpoint) (ExportResult, error) {
	result := ExportResult{Rows: make([]Row, 0, len(endpoints))}
	links := make([]string, 0, len(endpoints))
	complete := true
	for _, e := range endpoints {
		if e.Final != nil && e.Member != nil {
			var link string
			var reason *Reason
			var err error
			switch e.Row.Protocol {
			case "vless":
				link, reason, err = RenderVLESS(e)
			case "hysteria", "hysteria2":
				link, reason, err = RenderHysteria2(e)
			default:
				reason = unsupported(e.Path + ".protocol")
			}
			if err != nil {
				return ExportResult{}, err
			}
			if reason != nil {
				e.Row.Reasons = append(e.Row.Reasons, *reason)
				if e.Row.Status == "exportable" {
					e.Row.Status = "unsupported"
					if reason.Code != "unsupported_parameter" {
						e.Row.Status = "blocked"
					}
				}
			} else if e.Row.Status == "exportable" {
				e.Row.URI = &link
				links = append(links, link)
			}
		}
		if e.Row.URI == nil {
			complete = false
		}
		result.Rows = append(result.Rows, e.Row)
	}
	if complete {
		result.Artifact = &Artifact{"xui-links.txt", "text/plain; charset=utf-8", strings.Join(links, "\n") + "\n"}
	}
	return result, nil
}

// PreviewExport projects the already rendered result without another read.
func PreviewExport(result ExportResult) ExportResult { return result }
