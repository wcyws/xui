// Package httpapi composes the Controller HTTP API and SPA fallback.
package httpapi

import (
	"log/slog"
	"net/http"

	credentialhttp "github.com/wcyws/xui/internal/controller/httpapi/credentials"
)

const (
	// EventRouterBuilt identifies the single construction-time router log.
	EventRouterBuilt = "HTTP_ROUTER_BUILT"

	routerRouteCount = 6
)

// Services is the caller-owned dependency bundle for BuildRouter. It contains
// only the five existing credential service seams and the injected SPA handler.
type Services struct {
	CredentialReader     credentialhttp.CredentialReader
	CredentialListReader credentialhttp.CredentialListReader
	CredentialCreator    credentialhttp.CredentialCreator
	CredentialUpdater    credentialhttp.CredentialUpdater
	CredentialDeleter    credentialhttp.CredentialDeleter
	SPA                  http.Handler
}

// BuildRouter composes the credential API routes and the caller-owned SPA
// fallback without constructing services, repositories, databases, or other
// process dependencies.
func BuildRouter(services Services) http.Handler {
	api := http.NewServeMux()
	api.Handle("GET /api/v1/credentials", credentialhttp.NewListHandler(services.CredentialListReader))
	api.Handle("POST /api/v1/credentials", credentialhttp.NewCreateHandler(services.CredentialCreator))
	api.Handle("GET /api/v1/credentials/{id}", credentialhttp.NewHandler(services.CredentialReader))
	api.Handle("PATCH /api/v1/credentials/{id}", credentialhttp.NewUpdateHandler(services.CredentialUpdater))
	api.Handle("DELETE /api/v1/credentials/{id}", credentialhttp.NewDeleteHandler(services.CredentialDeleter))

	router := http.NewServeMux()
	router.Handle("/api/v1/", api)
	router.Handle("/", services.SPA)

	slog.Info(EventRouterBuilt, "route_count", routerRouteCount)
	return router
}
