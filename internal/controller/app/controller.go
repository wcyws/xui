package app

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"reflect"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/backup"
	domainbootstrap "github.com/wcyws/xui/internal/controller/bootstrap"
	domaincertificates "github.com/wcyws/xui/internal/controller/certificates"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincoreversions "github.com/wcyws/xui/internal/controller/coreversions"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	domaindd "github.com/wcyws/xui/internal/controller/dd"
	domaindeployment "github.com/wcyws/xui/internal/controller/deployment"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	domainexport "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	domainrelay "github.com/wcyws/xui/internal/controller/relay"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecertificates "github.com/wcyws/xui/internal/controller/store/certificates"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecloudflare "github.com/wcyws/xui/internal/controller/store/cloudflare"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storerelay "github.com/wcyws/xui/internal/controller/store/relay"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	storesystemops "github.com/wcyws/xui/internal/controller/store/systemops"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetemplates "github.com/wcyws/xui/internal/controller/store/templates"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	domainsystemops "github.com/wcyws/xui/internal/controller/systemops"
	domaintasks "github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/templates"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
	domainwarp "github.com/wcyws/xui/internal/controller/warp"
	"github.com/wcyws/xui/internal/xraymodel/security"
)

const (
	// EventAppBuildComponent identifies a failed Controller composition
	// dependency in the stable application error context.
	EventAppBuildComponent = "APP_BUILD_COMPONENT"
	// CodeAppBuildFailed identifies a Controller composition failure.
	CodeAppBuildFailed derrors.Code = "APP_BUILD_FAILED"

	controllerSSHConnectTimeout = time.Second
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
	ControllerRecovery     *backup.RecoveryService
	DB                     *sql.DB
	SecretCodec            domaincredentials.SecretCodec
	DashboardSummaryReader controllerdashboard.SummaryReader
	SPA                    http.Handler
	HTTPServer             HTTPServer
	NodePollingScheduler   NodePollingScheduler
}

// Controller retains the real client, credential, Draft, and Task service
// seams, the real Node creator, updater, and SSH tester, the optional dashboard
// summary reader, the caller-owned SPA handler, and the caller-owned server and
// polling consumer seams. It owns the production SSH connection manager so
// StartController can close the pool at process shutdown; all other
// dependencies remain caller owned.
type Controller struct {
	nodeDD                       *domaindd.Service
	nodeRecovery                 *backup.NodeRecoveryService
	certificates                 *domaincertificates.Service
	proxyProber                  *telemetry.ProxyProber
	probeService                 *domainnodes.ProbeService
	probePoller                  *telemetry.NodeSnapshotPoller
	Services                     httpapi.Services
	HTTPServer                   HTTPServer
	NodePollingScheduler         NodePollingScheduler
	nodeRepository               *storenodes.Repository
	connectionManager            *sshtransport.ConnectionManager
	unbindCredentialInvalidation func()
	deployment                   *domaindeployment.Service
	bootstrap                    *domainbootstrap.Service
	coreVersions                 *domaincoreversions.Service
	clientReset                  *domaintraffic.ClientResetService
	clientCycles                 *domaintraffic.ClientCycleService
	nodeReset                    *domaintraffic.NodeResetService
	customCommand                *domainsystemops.CustomCommandService
	commandTemplates             *domainsystemops.CommandTemplateService
	networkTuning                *domainsystemops.NetworkTuningService
	providerCleanup              *domainsystemops.ProviderCleanupService
	systemUpgrade                *domainsystemops.SystemUpgradeService
	aptUpdate                    *domainsystemops.AptUpdateService
	kernelInstall                *domainsystemops.KernelInstallService
	kernelDefault                *domainsystemops.KernelDefaultService
	nodeReboot                   *domainsystemops.NodeRebootService
	dispatcher                   *domaintasks.Dispatcher
}

// BuildController composes the real client create/read/update/assign, credential, Draft get/patch/validate/preview,
// and Task repositories and services plus the real Node repository, list reader,
// creator, and updater over the caller-owned, already-migrated database. It
// opens, migrates, or closes no resource and starts no consumer.
func BuildController(deps Dependencies) (*Controller, error) {
	if dependency, cause := invalidBuildDependency(deps); cause != nil {
		return nil, buildControllerError(dependency, cause)
	}

	transactor := storecore.NewTransactor(deps.DB)
	clientRepository := storeclients.NewRepository(deps.DB, transactor)
	repository := storecredentials.NewRepository(deps.DB, transactor)
	draftRepository := storedrafts.NewRepository(deps.DB, transactor)
	taskRepository := storetasks.NewRepository(deps.DB, transactor)
	nodeRepository := storenodes.NewRepository(deps.DB, transactor)
	authResolver := domaincredentials.NewAuthResolver(repository, deps.SecretCodec)
	hostKeyProvider := domainnodes.NewHostKeyProvider(nodeRepository)
	connectionManager := sshtransport.NewConnectionManager(
		nodeRepository,
		authResolver,
		hostKeyProvider,
		controllerSSHConnectTimeout,
	)
	taskLister := domaintasks.NewTaskLister(taskRepository)
	trafficRepository := storetraffic.NewRepository(deps.DB)
	patchService := domaindrafts.NewPatchService(draftRepository)
	relayService := domainrelay.NewService(transactor, storerelay.NewRepository(deps.DB, transactor), draftRepository, clientRepository)
	previewService := domaindrafts.NewPreviewService(transactor, draftRepository, clientRepository, relayService)
	validationService := domaindrafts.NewValidationService(transactor, draftRepository, clientRepository, relayService)
	validationService.ConfigureSingBoxNodeCheck(connectionManager)
	registry := domaintasks.NewHandlerRegistry()
	taskRunner := domaintasks.NewTaskRunner(taskRepository, registry)
	dispatcher := domaintasks.NewDispatcher(taskRunner)
	certificateService := domaincertificates.NewService(storecloudflare.NewRepository(deps.DB, transactor), storecertificates.NewRepository(deps.DB, transactor), nodeRepository, deps.SecretCodec, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	certificateService.ConfigureHostnameBinding(transactor, draftRepository, patchService)
	for _, kind := range []string{domaincertificates.DNSUpsertTaskKind, domaincertificates.DNSProxyTaskKind} {
		if err := registry.RegisterHandler(kind, certificateService.HandleDNSTask); err != nil {
			return nil, buildControllerError("cloudflare-dns-handler", err)
		}
	}
	for _, kind := range []string{domaincertificates.IssueTaskKind, domaincertificates.RenewTaskKind} {
		if err := registry.RegisterHandler(kind, certificateService.HandleTask); err != nil {
			return nil, buildControllerError("certificate-handler", err)
		}
	}
	pushService := domaindeployment.NewService(
		previewService, domaindrafts.NewRevisionService(draftRepository), trafficRepository,
		domaintraffic.NewClientEligibilityService(trafficRepository, storetraffic.NewContributionRepository(deps.DB)),
		draftRepository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher,
	)
	if err := registry.RegisterHandler(domaindeployment.PushTaskKind, pushService.HandleTask); err != nil {
		return nil, buildControllerError("push_handler", err)
	}
	relayDeployer := domainrelay.NewDeployer(relayService, clientRepository, pushService, domaintasks.NewTaskCreator(taskRepository), taskRunner, dispatcher)
	if err := registry.RegisterHandler(domaindeployment.RelayPushTaskKind, relayDeployer.HandleTask); err != nil {
		return nil, buildControllerError("relay_handler", err)
	}
	nodeReleaseResolver := domainbootstrap.NewGitHubResolver()
	bootstrapService := domainbootstrap.NewService(nodeRepository, nodeReleaseResolver, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	credentialReader := domaincredentials.NewCredentialReader(repository)
	bootstrapService.ConfigureOnboarding(onboardingAdmission{db: deps.DB, codec: deps.SecretCodec}, connectionManager, credentialReader, authResolver)
	if err := registry.RegisterHandler(domainbootstrap.DownloadRecoveryKind, bootstrapService.HandleOnboarding); err != nil {
		return nil, buildControllerError("onboarding_download_recovery", err)
	}
	if err := registry.RegisterHandler(domainbootstrap.PasswordPolicyKind, bootstrapService.HandlePasswordPolicy); err != nil {
		return nil, buildControllerError("onboarding_password_policy", err)
	}
	if err := registry.RegisterHandler(domainbootstrap.OnboardingKind, bootstrapService.HandleOnboarding); err != nil {
		return nil, buildControllerError("onboarding_handler", err)
	}
	bootstrapService.ConfigureManagementUpdate(hostKeyProvider, nodeReleaseResolver.ResolveManagementUpdate, connectionManager)
	if err := registry.RegisterHandler(domainbootstrap.TaskKind, bootstrapService.HandleTask); err != nil {
		return nil, buildControllerError("bootstrap_handler", err)
	}
	if err := registry.RegisterHandler(domainbootstrap.ManagementUpdateTaskKind, bootstrapService.HandleManagementUpdate); err != nil {
		return nil, buildControllerError("management_update_handler", err)
	}
	coreVersions := domaincoreversions.NewService(nodeRepository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher, authResolver)
	if err := registry.RegisterHandler(domaincoreversions.TaskKind, coreVersions.HandleTask); err != nil {
		return nil, buildControllerError("core_install_handler", err)
	}
	ledger := storetraffic.NewContributionRepository(deps.DB)
	eligibilitySync := domaintraffic.NewRecordedEligibilitySynchronizer(domaintraffic.NewClientEligibilityService(trafficRepository, ledger), domaintraffic.NewClientNodeReader(clientRepository, ledger), connectionManager, trafficRepository)
	clientReset := domaintraffic.NewClientResetService(clientRepository, ledger, eligibilitySync, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domaintraffic.ClientResetTaskKind, clientReset.HandleTask); err != nil {
		return nil, buildControllerError("client_reset_handler", err)
	}
	nodeReset := domaintraffic.NewNodeResetService(nodeRepository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domaintraffic.NodeResetTaskKind, nodeReset.HandleTask); err != nil {
		return nil, buildControllerError("node_reset_handler", err)
	}
	nodeTraffic := domaintraffic.NewNodeTrafficReader(nodeRepository, connectionManager, func(raw []byte) (contracttraffic.TrafficContributionSnapshot, error) {
		observation, err := telemetry.ParseNodeSnapshot(raw)
		if err != nil {
			return contracttraffic.TrafficContributionSnapshot{}, err
		}
		if observation.Traffic.Error != nil {
			return contracttraffic.TrafficContributionSnapshot{}, errors.New("Node traffic observation unavailable")
		}
		return observation.Traffic.Value, nil
	})
	clientCycles := domaintraffic.NewClientCycleService(transactor, clientRepository, trafficRepository, eligibilitySync)
	policyService := domaintraffic.NewTransactionalPolicyService(trafficRepository, nodeRepository, clientRepository,
		domaintraffic.NewNodeQuotaSynchronizer(connectionManager),
		eligibilitySync, transactor)
	nodeObservations := telemetry.NewNodeObservationReader(nodeRepository, connectionManager)
	exporter := domainexport.NewService(clientRepository, nodeRepository, domaintraffic.NewClientNodeReader(clientRepository, ledger), domaintraffic.NewClientEligibilityService(trafficRepository, ledger), policyService, domaindrafts.NewAppliedExportSourceReader(transactor, draftRepository, draftRepository), previewService, nodeObservations)
	probeRepo := storesnapshots.NewRepository(deps.DB, transactor)
	probePoller := telemetry.NewCompleteNodeSnapshotPoller(connectionManager, telemetry.NewNodeSnapshotStore(domaintraffic.NewContributionCoordinator(ledger, domaintraffic.NewRecordedEligibilitySynchronizer(domaintraffic.NewClientEligibilityService(trafficRepository, ledger), domaintraffic.NewClientNodeReader(clientRepository, ledger), connectionManager, trafficRepository))), probeRepo).WithManagementHealth(probeRepo).WithTrafficHistory(probeRepo)
	nodeRecovery := backup.NewNodeRecoveryService(deps.DB, nodeRepository, clientRepository, connectionManager, probePoller, domaintraffic.NewClientEligibilityService(trafficRepository, ledger), domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher, relayService)
	if err := registry.RegisterHandler(backup.NodeRestoreTaskKind, nodeRecovery.HandleTask); err != nil {
		return nil, buildControllerError("node_restore_handler", err)
	}
	nodeDD, err := domaindd.NewService(deps.DB, nodeRepository, authResolver, hostKeyProvider, nodeReleaseResolver, connectionManager, bootstrapService, nodeRecovery, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err != nil {
		return nil, buildControllerError("dd_service", err)
	}
	bootstrapService.ConfigureDDRecovery(nodeDD.PasswordPolicySource)
	if err := registry.RegisterHandler(domaindd.TaskKind, nodeDD.HandleTask); err != nil {
		return nil, buildControllerError("dd_handler", err)
	}
	proxyProber := &telemetry.ProxyProber{Repository: probeRepo, Source: productionProbeSource(exporter, nodeObservations)}
	nodeCards := &controllerdashboard.NodeCards{Nodes: nodeRepository, Snapshots: probeRepo, Probes: probeRepo, Candidates: productionProbeCandidates(transactor, nodeRepository, draftRepository, clientRepository)}
	probeService := &domainnodes.ProbeService{Nodes: nodeRepository, Creator: domaintasks.NewTaskCreator(taskRepository), Store: taskRepository, Dispatcher: dispatcher, Check: func(ctx context.Context, id string) error {
		_, managementErr := probePoller.PollNode(ctx, id)
		proxyErr := proxyProber.Check(ctx, id, true)
		snapshot, readErr := probeRepo.GetLatest(ctx, id)
		if readErr == nil && snapshot.State != telemetry.NodeSnapshotStateReady {
			readErr = errors.New("management check not healthy")
		}
		return errors.Join(managementErr, proxyErr, readErr)
	}}
	if err := registry.RegisterHandler(domainnodes.ProbeTaskKind, probeService.HandleTask); err != nil {
		return nil, err
	}
	credentialChanges := domaincredentials.NewChangeEvents(nodeRepository)
	providerCleanup := domainsystemops.NewProviderCleanupService(nodeRepository, connectionManager, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domainsystemops.ProviderCleanupTaskKind, providerCleanup.HandleTask); err != nil {
		return nil, buildControllerError("provider_cleanup_handler", err)
	}
	networkTuning := domainsystemops.NewNetworkTuningService(nodeRepository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domainsystemops.NetworkTuningTaskKind, networkTuning.HandleTask); err != nil {
		return nil, buildControllerError("network_tuning_handler", err)
	}
	for _, kind := range []string{domainsystemops.RouteTuningApplyKind, domainsystemops.RouteTuningRestoreKind} {
		if err := registry.RegisterHandler(kind, networkTuning.HandleRouteTask); err != nil {
			return nil, buildControllerError("route_tuning_handler", err)
		}
	}
	commandTemplates := domainsystemops.NewCommandTemplateService(nodeRepository, repository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domainsystemops.CommandTemplateTaskKind, commandTemplates.HandleTask); err != nil {
		return nil, buildControllerError("command_template_handler", err)
	}
	customCommand := domainsystemops.NewCustomCommandService(nodeRepository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domainsystemops.CustomCommandTaskKind, customCommand.HandleTask); err != nil {
		return nil, buildControllerError("custom_command_handler", err)
	}
	systemUpgrade := domainsystemops.NewSystemUpgradeService(nodeRepository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domainsystemops.SystemUpgradeTaskKind, systemUpgrade.HandleTask); err != nil {
		return nil, buildControllerError("system_upgrade_handler", err)
	}
	aptUpdate := domainsystemops.NewAptUpdateService(nodeRepository, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	kernelList := domainsystemops.NewKernelListReader(connectionManager)
	kernelInstall := domainsystemops.NewKernelInstallService(nodeRepository, kernelList, connectionManager, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	kernelDefaultReader := domainsystemops.NewKernelDefaultReader(nodeRepository, connectionManager)
	kernelDefault := domainsystemops.NewKernelDefaultService(nodeRepository, kernelDefaultReader, connectionManager, domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domainsystemops.KernelDefaultTaskKind, kernelDefault.HandleTask); err != nil {
		return nil, buildControllerError("kernel_default_handler", err)
	}
	if err := registry.RegisterHandler(domainsystemops.KernelInstallTaskKind, kernelInstall.HandleTask); err != nil {
		return nil, buildControllerError("kernel_install_handler", err)
	}
	if err := registry.RegisterHandler(domainsystemops.AptUpdateTaskKind, aptUpdate.HandleTask); err != nil {
		return nil, buildControllerError("apt_update_handler", err)
	}
	nodeReboot := domainsystemops.NewNodeRebootService(nodeRepository, connectionManager, connectionManager, connectionManager, domainsystemops.NewSystemInfoReader(connectionManager), domaintasks.NewTaskCreator(taskRepository), taskRepository, dispatcher)
	if err := registry.RegisterHandler(domainsystemops.NodeRebootTaskKind, nodeReboot.HandleTask); err != nil {
		return nil, buildControllerError("node_reboot_handler", err)
	}
	nodeDetail := domainnodes.NewNodeDetailReader(nodeRepository, telemetry.NewSavedObservationViewReader(storesnapshots.NewRepository(deps.DB, transactor)))
	services := httpapi.Services{
		DraftExporter:              backup.NewDraftExportService(transactor, draftRepository),
		DraftImporter:              backup.NewDraftImportService(transactor, draftRepository),
		WARP:                       domainwarp.NewService(),
		NodeRecovery:               nodeRecovery,
		NodeDD:                     nodeDD,
		ControllerRecovery:         deps.ControllerRecovery,
		Certificates:               certificateService,
		NodeCards:                  nodeCards,
		NodeProber:                 probeService,
		ProviderCleaner:            providerCleanup,
		NetworkTuner:               networkTuning,
		RouteTuner:                 networkTuning,
		CustomCommandRunner:        customCommand,
		CommandTemplates:           commandTemplates,
		CommandPresets:             domainsystemops.NewCommandPresetService(storesystemops.NewCommandPresetRepository(deps.DB, transactor)),
		SystemUpgrader:             systemUpgrade,
		AptUpdater:                 aptUpdate,
		NodeRebooter:               nodeReboot,
		KernelInstaller:            kernelInstall,
		KernelDefaultReader:        kernelDefaultReader,
		KernelDefaultSetter:        kernelDefault,
		NodeCloner:                 templates.NewNodeCloner(transactor, domainnodes.NewNodeRecordCloner(nodeRepository), draftRepository, trafficRepository),
		TemplateService:            templates.NewService(transactor, draftRepository, storetemplates.NewRepository(deps.DB, transactor), clientRepository),
		StaticExporter:             exporter,
		AllClientsExporter:         exporter,
		InboundCopier:              templates.NewInboundCopier(transactor, draftRepository, clientRepository),
		OutboundCopier:             templates.NewOutboundCopier(transactor, draftRepository),
		RealityKeyPairGenerator:    security.GenerateRealityKeyPair,
		RealityShortIDGenerator:    security.GenerateRealityShortID,
		NodeTrafficReader:          nodeTraffic,
		NodeTrafficResetter:        nodeReset,
		CoreVersions:               coreVersions,
		NodeOnboarder:              bootstrapService,
		NodeBootstrapper:           bootstrapService,
		NodeManagementUpdater:      bootstrapService,
		TrafficPolicy:              policyService,
		ClientTrafficReader:        domaintraffic.NewClientTrafficReader(clientRepository, ledger),
		ClientTrafficHistoryReader: controllerdashboard.NewClientTrafficHistoryReader(ledger),
		ClientObservationReader:    domaintraffic.NewClientObservationReader(domaintraffic.NewClientNodeReader(clientRepository, ledger), domaintraffic.NewClientEligibilityService(trafficRepository, ledger), nodeDetail),
		ClientTrafficResetter:      clientReset,
		ClientCycleReader:          clientCycles,
		ClientSyncReader:           domaintraffic.NewClientSyncReader(domaintraffic.NewClientNodeReader(clientRepository, ledger), domaintraffic.NewClientEligibilityService(trafficRepository, ledger), trafficRepository),
		ClientListReader:           domainclients.NewClientListReader(clientRepository),
		ClientReader:               domainclients.NewClientReader(clientRepository),
		ClientCreator:              domainclients.NewClientCreator(clientRepository),
		ClientUpdater:              domainclients.NewClientUpdater(transactor, clientRepository),
		NodeClientBindingUpdater:   domainclients.NewNodeClientBindingUpdater(transactor, clientRepository),
		ClientDeleter:              domainclients.NewClientDeleter(transactor, clientRepository),
		ClientAssigner:             domainclients.NewClientAssigner(clientRepository),
		ClientUnassigner:           domainclients.NewClientUnassigner(clientRepository),
		CredentialReader:           credentialReader,
		CredentialListReader:       domaincredentials.NewCredentialListReader(repository),
		CredentialCreator:          domaincredentials.NewCredentialCreator(repository, deps.SecretCodec),
		CredentialUpdater:          domaincredentials.NewCredentialUpdaterWithChanges(repository, deps.SecretCodec, credentialChanges),
		CredentialDeleter:          domaincredentials.NewCredentialDeleter(repository),
		DraftReader:                domaindrafts.NewGetService(draftRepository, domainclients.NewNodeClientListReader(clientRepository)),
		DraftPatcher:               patchService,
		RevisionLister:             domaindrafts.NewRevisionListService(draftRepository),
		DraftResetter:              domaindrafts.NewResetService(draftRepository, patchService),
		DraftValidator:             validationService,
		DraftCompiler:              previewService,
		DraftDiffer:                domaindrafts.NewDiffService(previewService, draftRepository),
		NodePusher:                 pushService,
		ReviewedPusher:             pushService,
		Relays:                     relayService,
		RelayDeployer:              relayDeployer,
		NodeCreator:                domainnodes.NewNodeCreator(nodeRepository),
		NodeListReader:             domainnodes.NewNodeListReader(nodeRepository),
		NodeUpdater:                domainnodes.NewNodeUpdater(nodeRepository, connectionManager),
		NodeDeleter:                domainnodes.NewNodeDeleter(nodeRepository),
		NodeDetailReader:           nodeDetail,
		NodeScopeHistoryReader:     controllerdashboard.NewNodeScopeHistoryReader(nodeRepository, probeRepo, telemetry.ProjectScopeSample),
		NodeResourceHistoryReader:  controllerdashboard.NewNodeResourceHistoryReader(nodeRepository, probeRepo, telemetry.ProjectResourceSample),
		NodeTrafficHistoryReader:   controllerdashboard.NewNodeTrafficHistoryReader(nodeRepository, probeRepo, telemetry.ProjectTrafficSample),
		NodeHostKeyConfirmer:       domainnodes.NewHostKeyConfirmer(nodeRepository, connectionManager, connectionManager),
		NodeSSHTester:              domainnodes.NewNodeSSHTester(nodeSSHRunAdapter{manager: connectionManager}, connectionManager),
		EditAuthTester:             sshtransport.EditAuthTester{Manager: connectionManager, Credentials: repository, OnReview: bootstrapService.RecordAuthReview},
		TaskReader:                 domaintasks.NewTaskReader(taskRepository),
		TaskLogReader:              taskRepository,
		TaskListReader:             controllerdashboard.NewRecentTaskReader(taskLister),
		KernelListReader:           kernelList,
		CoreServiceLogReader:       domainsystemops.NewCoreServiceLogReader(connectionManager),
		DashboardSummaryReader:     deps.DashboardSummaryReader,
		SPA:                        deps.SPA,
	}

	return &Controller{
		nodeDD:       nodeDD,
		nodeRecovery: nodeRecovery,
		certificates: certificateService,
		Services:     services,
		proxyProber:  proxyProber, probeService: probeService, probePoller: probePoller,
		HTTPServer:                   deps.HTTPServer,
		NodePollingScheduler:         deps.NodePollingScheduler,
		nodeRepository:               nodeRepository,
		connectionManager:            connectionManager,
		unbindCredentialInvalidation: WireCredentialInvalidation(credentialChanges, connectionManager),
		deployment:                   pushService,
		coreVersions:                 coreVersions,
		bootstrap:                    bootstrapService,
		clientReset:                  clientReset,
		clientCycles:                 clientCycles,
		nodeReset:                    nodeReset,
		customCommand:                customCommand,
		commandTemplates:             commandTemplates,
		networkTuning:                networkTuning,
		providerCleanup:              providerCleanup,
		systemUpgrade:                systemUpgrade,
		aptUpdate:                    aptUpdate,
		kernelInstall:                kernelInstall,
		kernelDefault:                kernelDefault,
		nodeReboot:                   nodeReboot,
		dispatcher:                   dispatcher,
	}, nil
}

// nodeSSHRunAdapter is the production C05-F04 Run adapter consumed by the
// C03-F06 NodeSSHTester. It exposes only the stdout and exit status required by
// the tester; transport stderr and connection state stay inside PM03.
type nodeSSHRunAdapter struct {
	manager *sshtransport.ConnectionManager
}

func (a nodeSSHRunAdapter) Run(ctx context.Context, nodeID, command string, stdin []byte) (domainnodes.SSHCommandResult, error) {
	result, err := a.manager.Run(ctx, nodeID, command, stdin)
	return domainnodes.SSHCommandResult{
		Stdout:   result.Stdout,
		ExitCode: result.ExitCode,
	}, err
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
