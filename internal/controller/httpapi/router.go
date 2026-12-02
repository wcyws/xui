// Package httpapi composes the Controller HTTP API and SPA fallback.
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/wcyws/xui/internal/controller/backup"
	domaincertificates "github.com/wcyws/xui/internal/controller/certificates"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/dd"
	bootstraphttp "github.com/wcyws/xui/internal/controller/httpapi/bootstrap"
	certificatehttp "github.com/wcyws/xui/internal/controller/httpapi/certificates"
	clienthttp "github.com/wcyws/xui/internal/controller/httpapi/clients"
	coreversionshttp "github.com/wcyws/xui/internal/controller/httpapi/coreversions"
	credentialhttp "github.com/wcyws/xui/internal/controller/httpapi/credentials"
	dashboardhttp "github.com/wcyws/xui/internal/controller/httpapi/dashboard"
	deploymenthttp "github.com/wcyws/xui/internal/controller/httpapi/deployment"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	exporthttp "github.com/wcyws/xui/internal/controller/httpapi/export"
	nodehttp "github.com/wcyws/xui/internal/controller/httpapi/nodes"
	recoveryhttp "github.com/wcyws/xui/internal/controller/httpapi/recovery"
	relayhttp "github.com/wcyws/xui/internal/controller/httpapi/relay"
	securityhttp "github.com/wcyws/xui/internal/controller/httpapi/security"
	systemopshttp "github.com/wcyws/xui/internal/controller/httpapi/systemops"
	taskhttp "github.com/wcyws/xui/internal/controller/httpapi/tasks"
	templatehttp "github.com/wcyws/xui/internal/controller/httpapi/templates"
	traffichttp "github.com/wcyws/xui/internal/controller/httpapi/traffic"
	warphttp "github.com/wcyws/xui/internal/controller/httpapi/warp"
	domainrelay "github.com/wcyws/xui/internal/controller/relay"
	domainsystemops "github.com/wcyws/xui/internal/controller/systemops"
	domainwarp "github.com/wcyws/xui/internal/controller/warp"
)

const (
	// EventRouterBuilt identifies the single construction-time router log.
	EventRouterBuilt = "HTTP_ROUTER_BUILT"

	routerRouteCount = 120
)

// Services is the caller-owned dependency bundle for BuildRouter. It contains
// the existing client create/read/assign, Draft get/patch/validate/compile, credential, Node
// create/list/update/SSH test, Task read/list, and system operation service
// seams, the optional dashboard summary reader, and the injected SPA handler.
type Services struct {
	DraftExporter              *backup.DraftExportService
	DraftImporter              *backup.DraftImportService
	CoreVersions               coreversionshttp.Provider
	WARP                       *domainwarp.Service
	Relays                     *domainrelay.Service
	RelayDeployer              *domainrelay.Deployer
	NodeRecovery               *backup.NodeRecoveryService
	NodeDD                     *dd.Service
	ControllerRecovery         *backup.RecoveryService
	Certificates               *domaincertificates.Service
	NodeTrafficHistoryReader   dashboardhttp.NodeTrafficHistoryReader
	ClientTrafficHistoryReader dashboardhttp.ClientTrafficHistoryReader
	NodeScopeHistoryReader     dashboardhttp.NodeScopeHistoryReader
	NodeResourceHistoryReader  dashboardhttp.NodeResourceHistoryReader
	NodeCards                  *controllerdashboard.NodeCards
	NodeProber                 nodehttp.NodeProber
	ProviderCleaner            systemopshttp.ProviderCleaner
	NetworkTuner               systemopshttp.NetworkTuner
	RouteTuner                 systemopshttp.RouteTuner
	CustomCommandRunner        systemopshttp.CustomCommandRunner
	CommandTemplates           systemopshttp.CommandTemplates
	CommandPresets             *domainsystemops.CommandPresetService
	SystemUpgrader             systemopshttp.SystemUpgrader
	AptUpdater                 systemopshttp.AptUpdater
	NodeRebooter               systemopshttp.NodeRebooter
	NodeCloner                 templatehttp.NodeCloner
	TemplateService            templatehttp.TemplateService
	StaticExporter             exporthttp.StaticExporter
	AllClientsExporter         exporthttp.AllClientsExporter
	InboundCopier              templatehttp.InboundCopier
	OutboundCopier             templatehttp.OutboundCopier
	RealityShortIDGenerator    securityhttp.RealityShortIDGenerator
	RealityKeyPairGenerator    securityhttp.RealityKeyPairGenerator
	NodeDetailReader           nodehttp.NodeDetailReader
	NodeTrafficReader          traffichttp.NodeTrafficReader
	NodeTrafficResetter        traffichttp.NodeTrafficResetter
	NodeOnboarder              bootstraphttp.NodeOnboarder
	NodeBootstrapper           bootstraphttp.NodeBootstrapper
	NodeManagementUpdater      bootstraphttp.NodeManagementUpdater
	TrafficPolicy              traffichttp.PolicyService
	ClientTrafficReader        traffichttp.ClientTrafficReader
	ClientObservationReader    traffichttp.ClientObservationReader
	ClientCycleReader          traffichttp.ClientCycleReader
	ClientSyncReader           traffichttp.ClientSyncReader
	ClientTrafficResetter      traffichttp.ClientTrafficResetter
	ClientListReader           clienthttp.ClientListReader
	ClientReader               clienthttp.ClientReader
	ClientCreator              clienthttp.ClientCreator
	ClientUpdater              clienthttp.ClientUpdater
	NodeClientBindingUpdater   clienthttp.NodeClientBindingUpdater
	ClientDeleter              clienthttp.ClientDeleter
	ClientAssigner             clienthttp.ClientAssigner
	ClientUnassigner           clienthttp.ClientUnassigner
	CredentialReader           credentialhttp.CredentialReader
	CredentialListReader       credentialhttp.CredentialListReader
	CredentialCreator          credentialhttp.CredentialCreator
	CredentialUpdater          credentialhttp.CredentialUpdater
	CredentialDeleter          credentialhttp.CredentialDeleter
	DraftReader                httpdrafts.DraftReader
	DraftPatcher               httpdrafts.DraftPatcher
	DraftValidator             httpdrafts.DraftValidator
	DraftCompiler              httpdrafts.DraftCompiler
	DraftDiffer                httpdrafts.DraftDiffer
	RevisionLister             httpdrafts.RevisionLister
	DraftResetter              httpdrafts.DraftResetter
	ReviewedPusher             deploymenthttp.ReviewedPusher
	NodePusher                 deploymenthttp.NodePusher
	NodeCreator                nodehttp.NodeCreator
	NodeListReader             nodehttp.NodeListReader
	NodeUpdater                nodehttp.NodeUpdater
	NodeDeleter                nodehttp.NodeDeleter
	NodeSSHTester              nodehttp.NodeSSHTester
	EditAuthTester             nodehttp.EditAuthTester
	NodeHostKeyConfirmer       nodehttp.HostKeyConfirmer
	TaskReader                 taskhttp.TaskReader
	TaskLogReader              taskhttp.TaskLogReader
	TaskListReader             taskhttp.TaskListReader
	KernelListReader           systemopshttp.KernelListReader
	CoreServiceLogReader       systemopshttp.CoreServiceLogReader
	KernelInstaller            systemopshttp.KernelInstaller
	KernelDefaultReader        systemopshttp.KernelDefaultReader
	KernelDefaultSetter        systemopshttp.KernelDefaultSetter
	DashboardSummaryReader     controllerdashboard.SummaryReader
	SPA                        http.Handler
}

// BuildRouter composes the credential, Draft get/patch/validate/compile, Node
// list/create/update, Node SSH test, Task read/list, kernel list, and dashboard
// summary API routes with the caller-owned SPA fallback without constructing
// services, repositories, databases, or other process dependencies.
func BuildRouter(services Services) http.Handler {
	api := http.NewServeMux()
	api.Handle("POST /api/v1/warp/generate", warphttp.NewHandler(services.WARP, domainwarp.Generate))
	api.Handle("POST /api/v1/warp/import", warphttp.NewHandler(services.WARP, domainwarp.Import))
	api.Handle("POST /api/v1/nodes/{id}/backup", recoveryhttp.NewNodeHandler(services.NodeRecovery, "backup"))
	api.Handle("POST /api/v1/nodes/{id}/dd", recoveryhttp.NewDDHandler(services.NodeDD, "start"))
	api.Handle("POST /api/v1/tasks/{id}/dd/resume", recoveryhttp.NewDDHandler(services.NodeDD, "resume"))
	api.Handle("POST /api/v1/nodes/{id}/restore/preview", recoveryhttp.NewNodeHandler(services.NodeRecovery, "preview"))
	api.Handle("POST /api/v1/nodes/{id}/restore", recoveryhttp.NewNodeHandler(services.NodeRecovery, "restore"))
	api.Handle("GET /api/v1/relays", relayhttp.NewHandler(services.Relays, services.RelayDeployer, "list"))
	api.Handle("POST /api/v1/relays", relayhttp.NewHandler(services.Relays, services.RelayDeployer, "create"))
	api.Handle("PATCH /api/v1/relays/{id}", relayhttp.NewHandler(services.Relays, services.RelayDeployer, "update"))
	api.Handle("DELETE /api/v1/relays/{id}", relayhttp.NewHandler(services.Relays, services.RelayDeployer, "delete"))
	api.Handle("POST /api/v1/relays/{id}/deploy", relayhttp.NewHandler(services.Relays, services.RelayDeployer, "deploy"))
	api.Handle("GET /api/v1/nodes/{id}/restore/{taskID}/state", recoveryhttp.NewNodeHandler(services.NodeRecovery, "state"))
	api.Handle("POST /api/v1/backup/controller", recoveryhttp.NewControllerHandler(services.ControllerRecovery, "backup"))
	api.Handle("POST /api/v1/restore/controller/preview", recoveryhttp.NewControllerHandler(services.ControllerRecovery, "preview"))
	api.Handle("POST /api/v1/restore/controller", recoveryhttp.NewControllerHandler(services.ControllerRecovery, "restore"))
	api.Handle("GET /api/v1/nodes/{id}/scope-history", dashboardhttp.NewNodeScopeHistoryHandler(services.NodeScopeHistoryReader))
	api.Handle("GET /api/v1/nodes/{id}/resource-history", dashboardhttp.NewNodeResourceHistoryHandler(services.NodeResourceHistoryReader))
	api.Handle("GET /api/v1/nodes/{id}/traffic-history", dashboardhttp.NewNodeTrafficHistoryHandler(services.NodeTrafficHistoryReader))
	api.Handle("GET /api/v1/traffic/client-history", dashboardhttp.NewClientTrafficHistoryHandler(services.ClientTrafficHistoryReader))
	api.Handle("GET /api/v1/nodes/{id}/system/services/remove", systemopshttp.NewProviderCleanupHandler(services.ProviderCleaner))
	api.Handle("POST /api/v1/nodes/{id}/system/services/remove", systemopshttp.NewProviderCleanupHandler(services.ProviderCleaner))
	api.Handle("POST /api/v1/system/route-tuning/preview", systemopshttp.NewRouteTuningPreviewHandler(services.RouteTuner))
	api.Handle("POST /api/v1/nodes/{id}/system/route-tuning", systemopshttp.NewRouteTuningApplyHandler(services.RouteTuner))
	api.Handle("GET /api/v1/nodes/{id}/system/route-tuning/{taskID}/restore", systemopshttp.NewRouteTuningRestorePreviewHandler(services.RouteTuner))
	api.Handle("POST /api/v1/nodes/{id}/system/route-tuning/{taskID}/restore", systemopshttp.NewRouteTuningRestoreHandler(services.RouteTuner))
	api.Handle("POST /api/v1/nodes/{id}/system/tuning", systemopshttp.NewNetworkTuningHandler(services.NetworkTuner))
	templates := systemopshttp.NewCommandTemplateHandler(services.CommandTemplates)
	api.HandleFunc("GET /api/v1/system/command-templates", templates.List)
	api.HandleFunc("POST /api/v1/nodes/{id}/command-templates/{template}/preview", templates.Preview)
	api.HandleFunc("POST /api/v1/nodes/{id}/command-templates/{template}/run", templates.Run)
	api.Handle("POST /api/v1/nodes/{id}/commands", systemopshttp.NewCustomCommandHandler(services.CustomCommandRunner))
	commandPresets := systemopshttp.NewCommandPresetsHandler(services.CommandPresets)
	api.Handle("GET /api/v1/system/command-presets", commandPresets)
	api.Handle("POST /api/v1/system/command-presets", commandPresets)
	api.Handle("PUT /api/v1/system/command-presets/{id}", commandPresets)
	api.Handle("DELETE /api/v1/system/command-presets/{id}", commandPresets)
	for _, entry := range []struct{ route, action string }{
		{"POST /api/v1/cloudflare/providers", "providers.create"}, {"GET /api/v1/cloudflare/providers", "providers.list"},
		{"POST /api/v1/hostnames", "hostnames.create"}, {"GET /api/v1/hostnames", "hostnames.list"},
		{"GET /api/v1/hostnames/{id}/dns-records", "dns.list"}, {"POST /api/v1/hostnames/{id}/dns-records", "dns.upsert"}, {"POST /api/v1/hostnames/{id}/dns-records/{record_id}/proxy", "dns.proxy"},
		{"POST /api/v1/certificate-profiles", "profiles.create"}, {"GET /api/v1/certificate-profiles", "profiles.list"},
		{"POST /api/v1/nodes/{id}/cfxhttp-preset", "cfxhttp-preset"},
		{"POST /api/v1/nodes/{id}/inbounds/{inbound_id}/hostname-binding", "hostname-binding"},
		{"POST /api/v1/nodes/{id}/certificates/issue", "issue"}, {"POST /api/v1/nodes/{id}/certificates/renew", "renew"}, {"GET /api/v1/nodes/{id}/certificates", "status"},
	} {
		api.Handle(entry.route, certificatehttp.NewHandler(services.Certificates, entry.action))
	}
	api.Handle("POST /api/v1/nodes/{id}/system/upgrade", systemopshttp.NewSystemUpgradeHandler(services.SystemUpgrader))
	api.Handle("POST /api/v1/nodes/{id}/system/reboot", systemopshttp.NewNodeRebootHandler(services.NodeRebooter))
	api.Handle("GET /api/v1/nodes/{id}/system/kernel/default", systemopshttp.NewKernelDefaultHandler(services.KernelDefaultReader, nil))
	api.Handle("POST /api/v1/nodes/{id}/system/kernel/default", systemopshttp.NewKernelDefaultHandler(nil, services.KernelDefaultSetter))
	api.Handle("POST /api/v1/nodes/{id}/system/kernel/install", systemopshttp.NewKernelInstallHandler(services.KernelInstaller))
	api.Handle("POST /api/v1/nodes/{id}/system/apt-update", systemopshttp.NewAptUpdateHandler(services.AptUpdater))
	api.Handle("GET /api/v1/tasks/{id}/events", taskhttp.NewEventsHandler(services.TaskLogReader))
	api.Handle("POST /api/v1/nodes/{id}/clone", templatehttp.NewCloneNodeHandler(services.NodeCloner))
	for _, route := range []string{"POST /api/v1/templates", "PATCH /api/v1/templates/{id}", "DELETE /api/v1/templates/{id}", "GET /api/v1/templates", "GET /api/v1/templates/{id}", "POST /api/v1/templates/{id}/instantiate"} {
		api.Handle(route, templatehttp.NewHandler(services.TemplateService))
	}
	api.Handle("POST /api/v1/subscriptions/export", exporthttp.NewHandler(services.StaticExporter))
	api.Handle("POST /api/v1/subscriptions/export/all-clients", exporthttp.NewAllClientsHandler(services.AllClientsExporter))
	api.Handle("POST /api/v1/nodes/{id}/inbounds/{inbound_id}/copy", templatehttp.NewCopyHandler(services.InboundCopier))
	api.Handle("POST /api/v1/nodes/{id}/outbounds/{outbound_id}/copy", templatehttp.NewOutboundCopyHandler(services.OutboundCopier))
	api.Handle("POST /api/v1/security/reality/short-id", securityhttp.NewRealityShortIDHandler(services.RealityShortIDGenerator))
	api.Handle("POST /api/v1/security/reality/keypair", securityhttp.NewRealityKeyPairHandler(services.RealityKeyPairGenerator))
	api.Handle("GET /api/v1/nodes/{id}", nodehttp.NewGetHandler(services.NodeDetailReader))
	api.Handle("GET /api/v1/nodes/{id}/traffic", traffichttp.NewNodeTrafficHandler(services.NodeTrafficReader))
	api.Handle("POST /api/v1/nodes/{id}/traffic/reset", traffichttp.NewNodeResetHandler(services.NodeTrafficResetter))
	api.Handle("GET /api/v1/core/versions", coreversionshttp.NewHandler(services.CoreVersions, "versions"))
	api.Handle("GET /api/v1/core/versions/official", coreversionshttp.NewHandler(services.CoreVersions, "official"))
	api.Handle("GET /api/v1/nodes/{id}/core/installed", coreversionshttp.NewHandler(services.CoreVersions, "installed"))
	api.Handle("POST /api/v1/nodes/{id}/core/install", coreversionshttp.NewHandler(services.CoreVersions, "install"))
	api.Handle("POST /api/v1/nodes/onboard", bootstraphttp.NewOnboardingHandler(services.NodeOnboarder))
	api.Handle("POST /api/v1/nodes/{id}/onboarding/download-recovery", bootstraphttp.NewDownloadRecoveryHandler(services.NodeOnboarder))
	policyHandler := bootstraphttp.NewPasswordPolicyHandler(services.NodeOnboarder)
	api.Handle("GET /api/v1/nodes/{id}/onboarding/password-policy", policyHandler)
	api.Handle("POST /api/v1/nodes/{id}/onboarding/password-policy", policyHandler)
	api.Handle("POST /api/v1/nodes/{id}/bootstrap", bootstraphttp.NewHandler(services.NodeBootstrapper))
	api.Handle("POST /api/v1/nodes/{id}/management/update", bootstraphttp.NewManagementUpdateHandler(services.NodeManagementUpdater))
	api.Handle("GET /api/v1/nodes/{id}/traffic-policy", traffichttp.NewPolicyHandler(services.TrafficPolicy, true))
	api.Handle("PATCH /api/v1/nodes/{id}/traffic-policy", traffichttp.NewPolicyHandler(services.TrafficPolicy, true))
	api.Handle("GET /api/v1/clients/{id}/traffic-policy", traffichttp.NewPolicyHandler(services.TrafficPolicy, false))
	api.Handle("PATCH /api/v1/clients/{id}/traffic-policy", traffichttp.NewPolicyHandler(services.TrafficPolicy, false))
	api.Handle("POST /api/v1/clients/{id}/traffic/reset", traffichttp.NewClientResetHandler(services.ClientTrafficResetter))
	api.Handle("GET /api/v1/clients/{id}/traffic", traffichttp.NewClientTrafficHandler(services.ClientTrafficReader))
	api.Handle("GET /api/v1/clients/{id}/traffic/sync", traffichttp.NewClientSyncHandler(services.ClientSyncReader))
	api.Handle("GET /api/v1/clients/{id}/traffic/cycle", traffichttp.NewClientCycleHandler(services.ClientCycleReader))
	api.Handle("GET /api/v1/clients/{id}/observation", traffichttp.NewClientObservationHandler(services.ClientObservationReader))
	api.Handle("GET /api/v1/clients", clienthttp.NewListHandler(services.ClientListReader))
	api.Handle("POST /api/v1/clients", clienthttp.NewCreateHandler(services.ClientCreator))
	api.Handle("GET /api/v1/clients/{id}", clienthttp.NewHandler(services.ClientReader))
	api.Handle("PATCH /api/v1/clients/{id}", clienthttp.NewUpdateHandler(services.ClientUpdater))
	api.Handle("DELETE /api/v1/clients/{id}", clienthttp.NewDeleteHandler(services.ClientDeleter))
	api.Handle("POST /api/v1/clients/{id}/assign", clienthttp.NewAssignHandler(services.ClientAssigner))
	api.Handle("PATCH /api/v1/nodes/{node}/clients/{client}", clienthttp.NewPatchBindingHandler(services.NodeClientBindingUpdater))
	api.Handle("DELETE /api/v1/clients/{id}/bindings/{node_id}", clienthttp.NewUnassignHandler(services.ClientUnassigner))
	api.Handle("GET /api/v1/credentials", credentialhttp.NewListHandler(services.CredentialListReader))
	api.Handle("POST /api/v1/credentials", credentialhttp.NewCreateHandler(services.CredentialCreator))
	api.Handle("GET /api/v1/credentials/{id}", credentialhttp.NewHandler(services.CredentialReader))
	api.Handle("PATCH /api/v1/credentials/{id}", credentialhttp.NewUpdateHandler(services.CredentialUpdater))
	api.Handle("DELETE /api/v1/credentials/{id}", credentialhttp.NewDeleteHandler(services.CredentialDeleter))
	api.Handle("GET /api/v1/nodes/{id}/revisions", httpdrafts.NewListRevisionsHandler(services.RevisionLister))
	api.Handle("POST /api/v1/nodes/{id}/draft/restore", httpdrafts.NewResetHandler(services.DraftResetter))
	api.Handle("POST /api/v1/nodes/{id}/draft/import", recoveryhttp.NewDraftImportHandler(services.DraftImporter))
	api.Handle("GET /api/v1/nodes/{id}/draft/export", recoveryhttp.NewDraftExportHandler(services.DraftExporter))
	api.Handle("GET /api/v1/nodes/{id}/draft", httpdrafts.NewGetHandler(services.DraftReader))
	api.Handle("PATCH /api/v1/nodes/{id}/draft", httpdrafts.NewPatchHandler(services.DraftPatcher))
	api.Handle("POST /api/v1/nodes/{id}/draft/validate", httpdrafts.NewValidateHandler(services.DraftValidator))
	api.Handle("POST /api/v1/nodes/{id}/draft/compile", httpdrafts.NewCompileHandler(services.DraftCompiler))
	api.Handle("GET /api/v1/nodes/{id}/draft/diff", httpdrafts.NewDiffHandler(services.DraftDiffer))
	api.Handle("GET /api/v1/nodes/{id}/push/review", deploymenthttp.ReviewHandler(services.ReviewedPusher))
	api.Handle("POST /api/v1/nodes/{id}/push/confirm", deploymenthttp.ConfirmHandler(services.ReviewedPusher))
	api.Handle("POST /api/v1/nodes/{id}/push", deploymenthttp.NewPushHandler(services.NodePusher))
	api.Handle("GET /api/v1/nodes", nodehttp.NewListHandler(services.NodeListReader))
	api.Handle("POST /api/v1/nodes", nodehttp.NewCreateHandler(services.NodeCreator))
	api.Handle("PATCH /api/v1/nodes/{id}", nodehttp.NewUpdateHandler(services.NodeUpdater))
	api.Handle("DELETE /api/v1/nodes/{id}", nodehttp.NewDeleteHandler(services.NodeDeleter))
	api.Handle("POST /api/v1/nodes/{id}/test-ssh", nodehttp.NewTestSSHHandler(services.NodeSSHTester))
	api.Handle("POST /api/v1/nodes/{id}/verify-auth", nodehttp.NewEditAuthHandler(services.EditAuthTester))
	api.Handle("POST /api/v1/nodes/{id}/ssh-host-key/confirm", nodehttp.NewConfirmHostKeyHandler(services.NodeHostKeyConfirmer))
	api.Handle("GET /api/v1/tasks", taskhttp.NewListHandler(services.TaskListReader))
	api.Handle("GET /api/v1/tasks/{id}", taskhttp.NewHandler(services.TaskReader))
	api.Handle("GET /api/v1/nodes/{id}/system/kernels", systemopshttp.NewHandler(services.KernelListReader))
	api.Handle("GET /api/v1/nodes/{id}/system/core-logs", systemopshttp.CoreServiceLogsHandler(services.CoreServiceLogReader))
	api.Handle("GET /api/v1/dashboard/nodes", dashboardhttp.NodeCardsHandler(services.NodeCards))
	api.Handle("GET /api/v1/nodes/{id}/probe-selections", nodehttp.ProbeSelectionsHandler(services.NodeCards))
	api.Handle("PUT /api/v1/nodes/{id}/probe-selections", nodehttp.ProbeSelectionsHandler(services.NodeCards))
	api.Handle("POST /api/v1/nodes/{id}/probe", nodehttp.ProbeHandler(services.NodeProber))
	api.Handle("GET /api/v1/dashboard/summary", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = dashboardhttp.NewSummaryHandler(services.DashboardSummaryReader).HandleDashboardSummary(w, r)
	}))

	router := http.NewServeMux()
	router.Handle("/api/v1/", api)
	router.Handle("/", services.SPA)

	slog.Info(EventRouterBuilt, "route_count", routerRouteCount)
	return router
}
