// Package nodes contains the PM02 Node HTTP adapters.
package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

const (
	eventNodeCreate      = "API_NODE_CREATE"
	operationCreate      = "httpapi.nodes.HandleCreateNode"
	eventNodeList        = "API_NODE_LIST"
	operationList        = "httpapi.nodes.HandleListNodes"
	eventNodeUpdate      = "API_NODE_UPDATE"
	operationUpdate      = "httpapi.nodes.HandleUpdateNode"
	eventNodeSSHTest     = "API_NODE_SSH_TEST"
	operationNodeSSHTest = "httpapi.nodes.HandleTestNodeSSH"
)

// NodeCreator is the narrow C03-F01 seam consumed by this handler. The HTTP
// adapter does not know about repositories, databases, transactions, or Node
// persistence details.
type NodeCreator interface {
	CreateNode(context.Context, domainnodes.CreateNodeInput) (domainnodes.Node, error)
}

// NodeListReader is the narrow C03-F05 seam consumed by this handler. The HTTP
// adapter does not know about repositories, databases, transactions, or Node
// persistence details.
type NodeListReader interface {
	ListNodes(context.Context, domainnodes.NodeFilter) ([]domainnodes.NodeSummary, error)
}

// NodeUpdater is the narrow C03-F02 seam consumed by this handler. The HTTP
// adapter does not know about repositories, databases, transactions, or Node
// connection cleanup details.
type NodeUpdater interface {
	UpdateNode(context.Context, string, domainnodes.UpdateNodePatch) (domainnodes.Node, error)
}

// NodeSSHTester is the narrow C03-F06 seam consumed by this handler. The HTTP
// adapter does not know about persistence, credentials, host keys, or SSH
// transport details.
type NodeSSHTester interface {
	TestNodeSSH(context.Context, string) (domainnodes.SSHTestResult, error)
}

// CreateNodeRequest is the complete HTTP body contract for C02-F09. The
// service owns identity and timestamps; neither is accepted as request data.
type CreateNodeRequest struct {
	Alias      string `json:"alias"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Credential string `json:"credential"`
}

// UpdateNodeRequest is the HTTP body contract for C02-F11. Pointer fields
// preserve missing-field presence for the domain patch.
type UpdateNodeRequest struct {
	Alias        *string `json:"alias"`
	Host         *string `json:"host"`
	SSHPort      *int    `json:"ssh_port"`
	CredentialID *string `json:"credential_id"`
}

func (request *UpdateNodeRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Alias        json.RawMessage `json:"alias"`
		Host         json.RawMessage `json:"host"`
		SSHPort      json.RawMessage `json:"ssh_port"`
		CredentialID json.RawMessage `json:"credential_id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	alias, err := decodeUpdateString(raw.Alias, "alias")
	if err != nil {
		return err
	}
	host, err := decodeUpdateString(raw.Host, "host")
	if err != nil {
		return err
	}
	sshPort, err := decodeUpdateInt(raw.SSHPort, "ssh_port")
	if err != nil {
		return err
	}
	credentialID, err := decodeUpdateString(raw.CredentialID, "credential_id")
	if err != nil {
		return err
	}

	request.Alias = alias
	request.Host = host
	request.SSHPort = sshPort
	request.CredentialID = credentialID
	return nil
}

func decodeUpdateString(raw json.RawMessage, field string) (*string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if isJSONNull(raw) {
		return nil, &json.UnmarshalTypeError{Value: "null", Type: reflect.TypeOf(""), Field: field}
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return &value, nil
}

func decodeUpdateInt(raw json.RawMessage, field string) (*int, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if isJSONNull(raw) {
		return nil, &json.UnmarshalTypeError{Value: "null", Type: reflect.TypeOf(0), Field: field}
	}
	var value int
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return &value, nil
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

// NodeSSHTestResponse is the safe HTTP DTO for C02-F13. The command outputs
// are explicit strings so encoding/json never exposes the domain byte slices
// as base64.
type NodeSSHTestResponse struct {
	DNS       bool   `json:"dns"`
	Connect   bool   `json:"connect"`
	Auth      bool   `json:"auth"`
	Command   bool   `json:"command"`
	Uname     string `json:"uname"`
	OSRelease string `json:"os_release"`
}

// NodeSummaryResponse is the persisted seven-field wire DTO for C02-F08. It
// intentionally contains no status, Snapshot, or Xray data.
type NodeSummaryResponse struct {
	ID           string    `json:"id"`
	Alias        string    `json:"alias"`
	Host         string    `json:"host"`
	SSHPort      int       `json:"ssh_port"`
	CredentialID string    `json:"credential_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Handler serves the Node endpoints owned by this package. Its dependencies
// are caller-owned and remain at their existing C03 seams.
type Handler struct {
	creator      NodeCreator
	listReader   NodeListReader
	updater      NodeUpdater
	sshTester    NodeSSHTester
	serveList    bool
	serveUpdate  bool
	serveSSHTest bool
}

// NewCreateHandler binds the existing C03-F01 Node creator. It does not open a
// database, create a repository, or register a route.
func NewCreateHandler(creator NodeCreator) *Handler {
	return &Handler{creator: creator}
}

// NewListHandler binds the existing C03-F05 Node list reader. It does not open
// a database, create a repository, or register a route.
func NewListHandler(reader NodeListReader) *Handler {
	return &Handler{listReader: reader, serveList: true}
}

// NewUpdateHandler binds the existing C03-F02 Node updater. It does not open
// a database, create a repository, or register a route.
func NewUpdateHandler(updater NodeUpdater) *Handler {
	return &Handler{updater: updater, serveUpdate: true}
}

// NewTestSSHHandler binds the existing C03-F06 Node SSH tester. It does not
// open a database, create a repository, or register a route.
func NewTestSSHHandler(tester NodeSSHTester) *Handler {
	return &Handler{sshTester: tester, serveSSHTest: true}
}

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe creator or response-writer failures should invoke
// HandleCreateNode directly; ServeHTTP has no error return in the net/http
// contract.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case h != nil && h.serveSSHTest:
		_ = h.HandleTestNodeSSH(w, r)
	case h != nil && h.serveUpdate:
		_ = h.HandleUpdateNode(w, r)
	case h != nil && h.serveList:
		_ = h.HandleListNodes(w, r)
	default:
		_ = h.HandleCreateNode(w, r)
	}
}

// HandleUpdateNode implements C02-F11 for PATCH /api/v1/nodes/{id}. It
// decodes the four presence-aware request fields, passes the exact request
// context and path value to C03-F02, and emits the complete persisted Node.
// Decode, updater, and writer failures remain observable, with errors.Join
// preserving both causes when a response write also fails.
func (h *Handler) HandleUpdateNode(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("node HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("node HTTP request is unavailable")
	}

	ctx := r.Context()
	if h == nil || isNilLike(h.updater) {
		dependencyErr := nodeUpdateHandlerError()
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	var request UpdateNodeRequest
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	patch := domainnodes.UpdateNodePatch{
		Alias:        request.Alias,
		Host:         request.Host,
		SSHPort:      request.SSHPort,
		CredentialID: request.CredentialID,
	}
	if patch.Alias == nil && patch.Host == nil && patch.SSHPort == nil && patch.CredentialID == nil {
		validationErr := derrors.Invalid("node update patch is empty", operationUpdate).
			WithContext(
				"event", eventNodeUpdate,
				"phase", "validation",
			)
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](validationErr))
		return joinErrors(validationErr, writeErr)
	}

	updated, updateErr := h.updater.UpdateNode(ctx, r.PathValue("id"), patch)
	if updateErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](updateErr))
		return joinErrors(updateErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(updated))
}

// HandleCreateNode implements C02-F09. It decodes the four request fields
// through the shared C02 decoder, translates them into the existing C03-F01
// logical input, and passes the exact request context to CreateNode once. The
// service owns validation, persistence, and the returned Node; this adapter
// does not inspect path/query values or duplicate service logic. Decode,
// creator, and writer failures remain observable, with errors.Join preserving
// both causes when a response write also fails.
func (h *Handler) HandleCreateNode(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("node HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("node HTTP request is unavailable")
	}

	ctx := r.Context()
	if h == nil || isNilLike(h.creator) {
		dependencyErr := nodeCreateHandlerError()
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	var request CreateNodeRequest
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	created, createErr := h.creator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias:      request.Alias,
		Host:       request.Host,
		Port:       request.Port,
		Credential: request.Credential,
	})
	if createErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](createErr))
		return joinErrors(createErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(created))
}

// HandleListNodes implements C02-F08 for the bodyless GET /api/v1/nodes
// route. It passes the exact request context and one empty NodeFilter to
// C03-F05, never reads the request body or query values, and emits only the
// persisted seven-field Node summary. Provider and writer failures remain
// observable, with errors.Join preserving both causes when both fail.
func (h *Handler) HandleListNodes(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("node HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("node HTTP request is unavailable")
	}

	ctx := r.Context()
	if h == nil || isNilLike(h.listReader) {
		dependencyErr := nodeListHandlerError()
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]NodeSummaryResponse](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	nodeSummaries, listErr := h.listReader.ListNodes(ctx, domainnodes.NodeFilter{})
	if listErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]NodeSummaryResponse](listErr))
		return joinErrors(listErr, writeErr)
	}

	wireSummaries := make([]NodeSummaryResponse, len(nodeSummaries))
	for index, summary := range nodeSummaries {
		wireSummaries[index] = NodeSummaryResponse{
			ID:           summary.ID,
			Alias:        summary.Alias,
			Host:         summary.Host,
			SSHPort:      summary.SSHPort,
			CredentialID: summary.CredentialID,
			CreatedAt:    summary.CreatedAt,
			UpdatedAt:    summary.UpdatedAt,
		}
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(wireSummaries))
}

// HandleTestNodeSSH implements C02-F13 for the bodyless canonical route
// POST /api/v1/nodes/{id}/test-ssh. It passes the exact Go 1.25 path value to
// C03-F06 and never decodes a request body or inspects query parameters. The
// successful byte outputs are explicitly converted to UTF-8 JSON strings.
// Known C03-F06 stage failures use a safe wire error while the returned error
// remains the original value, preserving its complete phase/cause chain for
// callers and logs.
func (h *Handler) HandleTestNodeSSH(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("node HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("node HTTP request is unavailable")
	}

	ctx := r.Context()
	nodeID := r.PathValue("id")
	if h == nil || isNilLike(h.sshTester) {
		dependencyErr := nodeSSHTestHandlerError(nodeID)
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[NodeSSHTestResponse](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	testResult, testErr := h.sshTester.TestNodeSSH(ctx, nodeID)
	if testErr != nil {
		wireErr := nodeSSHTestWireError(testErr, nodeID)
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[NodeSSHTestResponse](wireErr))
		return joinErrors(testErr, writeErr)
	}

	return common.WriteAPIResultContext(w, ctx, result.Ok(NodeSSHTestResponse{
		DNS:       testResult.DNS,
		Connect:   testResult.Connect,
		Auth:      testResult.Auth,
		Command:   testResult.Command,
		Uname:     string(testResult.Uname),
		OSRelease: string(testResult.OSRelease),
	}))
}

func nodeCreateHandlerError() error {
	return derrors.New(derrors.CodeUnavailable, "node create HTTP handler is unavailable").
		WithOp(operationCreate).
		WithContext(
			"event", eventNodeCreate,
			"phase", "dependencies",
		)
}

func nodeListHandlerError() error {
	return derrors.New(derrors.CodeUnavailable, "node list HTTP handler is unavailable").
		WithOp(operationList).
		WithContext(
			"event", eventNodeList,
			"phase", "dependencies",
		)
}

func nodeUpdateHandlerError() error {
	return derrors.New(derrors.CodeUnavailable, "node update HTTP handler is unavailable").
		WithOp(operationUpdate).
		WithContext(
			"event", eventNodeUpdate,
			"phase", "dependencies",
		)
}

func nodeSSHTestHandlerError(nodeID string) error {
	return derrors.New(derrors.CodeUnavailable, "node SSH test HTTP handler is unavailable").
		WithOp(operationNodeSSHTest).
		WithContext(
			"event", eventNodeSSHTest,
			"phase", "dependencies",
			"node_id", nodeID,
		)
}

func nodeSSHTestWireError(err error, nodeID string) error {
	phase, ok := nodeSSHTestErrorPhase(err)
	if !ok {
		return err
	}
	return derrors.Unavailable(
		"node SSH test failed at "+phase,
		operationNodeSSHTest,
		"event", eventNodeSSHTest,
		"phase", phase,
		"node_id", nodeID,
	).WithWrap(err)
}

func nodeSSHTestErrorPhase(err error) (string, bool) {
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != domainnodes.CodeNodeSSHTestFailed {
		return "", false
	}
	for _, pair := range domainErr.Context {
		if pair.Key != "phase" {
			continue
		}
		switch pair.Value {
		case "dns", "connect", "auth", "command":
			return pair.Value, true
		default:
			return "", false
		}
	}
	return "", false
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

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
