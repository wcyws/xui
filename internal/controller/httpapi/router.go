// Package httpapi composes the Controller HTTP API and SPA fallback.
package httpapi

import (
	"log/slog"
	"net/http"

	credentialhttp "github.com/wcyws/xui/internal/controller/httpapi/credentials"
	nodehttp "github.com/wcyws/xui/internal/controller/httpapi/nodes"
)

const (
	// EventRouterBuilt identifies the single construction-time router log.
	EventRouterBuilt = "HTTP_ROUTER_BUILT"

	routerRouteCount = 7
)

// Services is the caller-owned dependency bundle for BuildRouter. It contains
// the existing credential and Node create service seams plus the injected SPA
// handler.
type Services struct {
	CredentialReader     credentialhttp.CredentialReader
	CredentialListReader credentialhttp.CredentialListReader
	CredentialCreator    credentialhttp.CredentialCreator
	CredentialUpdater    credentialhttp.CredentialUpdater
	CredentialDeleter    credentialhttp.CredentialDeleter
	NodeCreator          nodehttp.NodeCreator
	SPA                  http.Handler
}

// BuildRouter composes the credential and Node create API routes with the
// caller-owned SPA fallback without constructing services, repositories,
// databases, or other process dependencies.
func BuildRouter(services Services) http.Handler {
	api := http.NewServeMux()
	api.Handle("GET /api/v1/credentials", credentialhttp.NewListHandler(services.CredentialListReader))
	api.Handle("POST /api/v1/credentials", credentialhttp.NewCreateHandler(services.CredentialCreator))
	api.Handle("GET /api/v1/credentials/{id}", credentialhttp.NewHandler(services.CredentialReader))
	api.Handle("PATCH /api/v1/credentials/{id}", credentialhttp.NewUpdateHandler(services.CredentialUpdater))
	api.Handle("DELETE /api/v1/credentials/{id}", credentialhttp.NewDeleteHandler(services.CredentialDeleter))
	api.Handle("POST /api/v1/nodes", nodehttp.NewCreateHandler(services.NodeCreator))

	router := http.NewServeMux()
	router.Handle("/api/v1/", api)
	router.Handle("/", services.SPA)

	slog.Info(EventRouterBuilt, "route_count", routerRouteCount)
	return router
}
