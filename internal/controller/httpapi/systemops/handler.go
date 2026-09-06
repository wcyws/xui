// Package systemops contains the PM13 system operations HTTP adapters.
package systemops

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainsystemops "github.com/wcyws/xui/internal/controller/systemops"
)

const (
	eventKernelList     = "API_KERNEL_LIST"
	operationKernelList = "httpapi.systemops.HandleKernelList"
)

// KernelListReader is the narrow C25-F04 service seam consumed by this
// handler. The HTTP adapter does not know about SSH transport, repositories,
// or persistence.
type KernelListReader interface {
	ListAvailableKernels(context.Context, string) ([]domainsystemops.KernelPackage, error)
}

// KernelResponse is the three-field wire DTO for C02-F50. It deliberately
// excludes all provider and transport details.
type KernelResponse struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	Architecture string `json:"architecture"`
}

// Handler serves the available-kernel HTTP endpoint. Its reader is
// caller-owned and remains at the existing C25-F04 seam.
type Handler struct {
	reader KernelListReader
}

// NewHandler binds the existing C25-F04 kernel list reader. It does not open
// a database, create a transport, or register a route.
func NewHandler(reader KernelListReader) *Handler {
	return &Handler{reader: reader}
}

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe reader or response-writer failures should invoke
// HandleKernelList directly; ServeHTTP has no error return in the net/http
// contract.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleKernelList(w, r)
}

// HandleKernelList implements C02-F50 for the bodyless GET
// /api/v1/nodes/{id}/system/kernels route. It passes the exact request context
// and Go path value to C25-F04 once, preserves provider order, and emits only
// the three-field kernel DTO through the shared response envelope. Provider
// and writer failures remain observable, with errors.Join preserving both
// causes when both fail.
func (h *Handler) HandleKernelList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	nodeID := r.PathValue("id")
	if isNilKernelListReader(h.reader) {
		dependencyErr := kernelListHandlerError(nodeID)
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]KernelResponse](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	kernels, listErr := h.reader.ListAvailableKernels(ctx, nodeID)
	if listErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]KernelResponse](listErr))
		return joinErrors(listErr, writeErr)
	}

	wireKernels := make([]KernelResponse, len(kernels))
	for index, kernel := range kernels {
		wireKernels[index] = KernelResponse{
			Name:         kernel.Name,
			Version:      kernel.Version,
			Architecture: kernel.Architecture,
		}
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(wireKernels))
}

func isNilKernelListReader(reader KernelListReader) bool {
	if reader == nil {
		return true
	}
	value := reflect.ValueOf(reader)
	return value.Kind() == reflect.Pointer && value.IsNil()
}

func kernelListHandlerError(nodeID string) error {
	return derrors.Unavailable(
		"kernel list HTTP handler is unavailable",
		operationKernelList,
		"event", eventKernelList,
		"phase", "dependencies",
		"node_id", nodeID,
	)
}

func joinErrors(primary, secondary error) error {
	switch {
	case primary == nil:
		return secondary
	case secondary == nil:
		return primary
	default:
		return errors.Join(primary, secondary)
	}
}
