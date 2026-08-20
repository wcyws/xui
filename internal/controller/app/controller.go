package app

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

const (
	// EventAppBuildComponent identifies a failed Controller composition
	// dependency in the stable application error context.
	EventAppBuildComponent = "APP_BUILD_COMPONENT"
	// CodeAppBuildFailed identifies a Controller composition failure.
	CodeAppBuildFailed derrors.Code = "APP_BUILD_FAILED"
)

// HTTPServer is the caller-owned HTTP lifecycle seam retained by Controller.
// BuildController does not invoke it.
type HTTPServer interface {
	Start(context.Context, http.Handler) error
}

// NodePollingScheduler is the caller-owned node polling seam retained by
// Controller. BuildController does not invoke it.
type NodePollingScheduler interface {
	ScheduleNodePolling(context.Context) error
}

// Dependencies contains the already-prepared hard resources required to
// compose a Controller plus the optional dashboard summary reader and
// NodePollingScheduler. The caller owns every resource's lifecycle.
type Dependencies struct {
	DB                     *sql.DB
	SecretCodec            domaincredentials.SecretCodec
	DashboardSummaryReader controllerdashboard.SummaryReader
	SPA                    http.Handler
	HTTPServer             HTTPServer
	NodePollingScheduler   NodePollingScheduler
}

// Controller retains the five real credential service seams, the real Node
// creator, the optional dashboard summary reader, the caller-owned SPA
// handler, and the caller-owned server and polling consumer seams. It owns
// none of their lifecycle.
type Controller struct {
	Services             httpapi.Services
	HTTPServer           HTTPServer
	NodePollingScheduler NodePollingScheduler
}

// BuildController composes one real credential repository and its five
// services plus the real Node repository and creator over the caller-owned,
// already-migrated database. It opens, migrates, or closes no resource and
// starts no consumer.
func BuildController(deps Dependencies) (*Controller, error) {
	if dependency, cause := invalidBuildDependency(deps); cause != nil {
		return nil, buildControllerError(dependency, cause)
	}

	transactor := storecore.NewTransactor(deps.DB)
	repository := storecredentials.NewRepository(deps.DB, transactor)
	nodeRepository := storenodes.NewRepository(deps.DB, transactor)
	services := httpapi.Services{
		CredentialReader:       domaincredentials.NewCredentialReader(repository),
		CredentialListReader:   domaincredentials.NewCredentialListReader(repository),
		CredentialCreator:      domaincredentials.NewCredentialCreator(repository, deps.SecretCodec),
		CredentialUpdater:      domaincredentials.NewCredentialUpdater(repository, deps.SecretCodec),
		CredentialDeleter:      domaincredentials.NewCredentialDeleter(repository),
		NodeCreator:            domainnodes.NewNodeCreator(nodeRepository),
		DashboardSummaryReader: deps.DashboardSummaryReader,
		SPA:                    deps.SPA,
	}

	return &Controller{
		Services:             services,
		HTTPServer:           deps.HTTPServer,
		NodePollingScheduler: deps.NodePollingScheduler,
	}, nil
}

func invalidBuildDependency(deps Dependencies) (string, error) {
	if deps.DB == nil {
		return "db", errors.New("db dependency must not be nil")
	}
	if cause := unusableSecretCodec(deps.SecretCodec); cause != nil {
		return "secret_codec", cause
	}
	switch {
	case isNilLike(deps.SPA):
		return "spa", errors.New("spa dependency must not be nil")
	case isNilLike(deps.HTTPServer):
		return "http_server", errors.New("http server dependency must not be nil")
	default:
		return "", nil
	}
}

func unusableSecretCodec(codec domaincredentials.SecretCodec) error {
	result := codec.Decode(nil)
	if result.IsErr() {
		cause := result.Err()
		if code, ok := derrors.CodeOf(cause); ok && code == domaincredentials.CodeSecretCodecInvalidKey {
			return cause
		}
	}
	return nil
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

func buildControllerError(dependency string, cause error) error {
	return derrors.New(CodeAppBuildFailed, "controller build failed").
		WithOp("app.BuildController").
		WithContext(
			"event", EventAppBuildComponent,
			"phase", "dependencies",
			"dependency", dependency,
		).
		WithWrap(cause)
}
