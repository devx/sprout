package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	coreallocation "github.com/opencenter/openCenter-sprout/internal/core/allocation"
	"github.com/opencenter/openCenter-sprout/internal/core/approval"
	"github.com/opencenter/openCenter-sprout/internal/core/audit"
	"github.com/opencenter/openCenter-sprout/internal/core/day2"
	"github.com/opencenter/openCenter-sprout/internal/core/discovery"
	"github.com/opencenter/openCenter-sprout/internal/core/evidence"
	"github.com/opencenter/openCenter-sprout/internal/core/integrationjob"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
	"github.com/opencenter/openCenter-sprout/internal/core/policy"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/modules/artifacts"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
	allocationprovider "github.com/opencenter/openCenter-sprout/internal/providers/allocation"
	dnsprovider "github.com/opencenter/openCenter-sprout/internal/providers/dns"
	ipamprovider "github.com/opencenter/openCenter-sprout/internal/providers/ipam"
	networkprovider "github.com/opencenter/openCenter-sprout/internal/providers/network"
)

var ErrForbidden = errors.New("forbidden")

type repository interface {
	CreateSite(ctx context.Context, item site.Site) error
	GetSite(ctx context.Context, id string) (site.Site, error)
	GetSiteBySlug(ctx context.Context, slug string) (site.Site, error)
	ListSites(ctx context.Context) ([]site.Site, error)
	UpdateSite(ctx context.Context, item site.Site) error
	CreateAgent(ctx context.Context, item site.Agent) error
	GetAgent(ctx context.Context, id string) (site.Agent, error)
	ListAgents(ctx context.Context, siteID string) ([]site.Agent, error)
	UpdateAgent(ctx context.Context, item site.Agent) error
	CreateMachine(ctx context.Context, item machine.Machine) error
	GetMachine(ctx context.Context, id string) (machine.Machine, error)
	UpdateMachine(ctx context.Context, item machine.Machine) error
	ListMachines(ctx context.Context, siteID string) ([]machine.Machine, error)
	CreateNetwork(ctx context.Context, item corenetwork.Network) error
	GetNetwork(ctx context.Context, id string) (corenetwork.Network, error)
	ListNetworks(ctx context.Context, siteID string) ([]corenetwork.Network, error)
	CreateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error
	UpdateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error
	FindActiveIPAllocation(ctx context.Context, networkID, machineID string) (corenetwork.IPAllocation, error)
	ListIPAllocations(ctx context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error)
	CreateDiscovery(ctx context.Context, item discovery.Record) error
	GetDiscovery(ctx context.Context, id string) (discovery.Record, error)
	UpdateDiscovery(ctx context.Context, item discovery.Record) error
	ListDiscoveries(ctx context.Context, siteID string) ([]discovery.Record, error)
	CreateArtifact(ctx context.Context, item provisioning.Artifact) error
	GetArtifactByRef(ctx context.Context, ref string) (provisioning.Artifact, error)
	GetArtifact(ctx context.Context, id string) (provisioning.Artifact, error)
	ListArtifacts(ctx context.Context) ([]provisioning.Artifact, error)
	CreateImage(ctx context.Context, item provisioning.Image) error
	GetImageByRef(ctx context.Context, ref string) (provisioning.Image, error)
	GetImage(ctx context.Context, id string) (provisioning.Image, error)
	ListImages(ctx context.Context) ([]provisioning.Image, error)
	CreateProfile(ctx context.Context, item provisioning.Profile) error
	GetProfileByRef(ctx context.Context, ref string) (provisioning.Profile, error)
	GetProfile(ctx context.Context, id string) (provisioning.Profile, error)
	ListProfiles(ctx context.Context) ([]provisioning.Profile, error)
	CreateApproval(ctx context.Context, item approval.Record) error
	GetApproval(ctx context.Context, id string) (approval.Record, error)
	ListApprovals(ctx context.Context, machineID string) ([]approval.Record, error)
	CreateActionExecution(ctx context.Context, item day2.Execution) error
	GetActionExecution(ctx context.Context, id string) (day2.Execution, error)
	GetActionExecutionByWorkflowID(ctx context.Context, workflowID string) (day2.Execution, error)
	UpdateActionExecution(ctx context.Context, item day2.Execution) error
	ListActionExecutions(ctx context.Context, machineID string) ([]day2.Execution, error)
	CreateEvidence(ctx context.Context, item evidence.Record) error
	ListEvidence(ctx context.Context, executionID string) ([]evidence.Record, error)
	CreatePolicyDecision(ctx context.Context, item policy.Decision) error
	ListPolicyDecisions(ctx context.Context, machineID string) ([]policy.Decision, error)
	CreateIntegrationJob(ctx context.Context, item integrationjob.Job) error
	GetIntegrationJob(ctx context.Context, id string) (integrationjob.Job, error)
	UpdateIntegrationJob(ctx context.Context, item integrationjob.Job) error
	ListIntegrationJobs(ctx context.Context, siteID string) ([]integrationjob.Job, error)
	CreateSyncJob(ctx context.Context, item syncjob.Job) error
	GetSyncJob(ctx context.Context, id string) (syncjob.Job, error)
	UpdateSyncJob(ctx context.Context, item syncjob.Job) error
	ListSyncJobs(ctx context.Context, siteID string) ([]syncjob.Job, error)
	CreateWorkflow(ctx context.Context, item workflow.Run) error
	GetWorkflow(ctx context.Context, id string) (workflow.Run, error)
	UpdateWorkflow(ctx context.Context, item workflow.Run) error
	ListWorkflows(ctx context.Context, machineID string) ([]workflow.Run, error)
	AddWorkflowEvent(ctx context.Context, item workflow.Event) error
	ListWorkflowEvents(ctx context.Context, workflowID string) ([]workflow.Event, error)
	CreateAuditEvent(ctx context.Context, item audit.Event) error
	ListAuditEvents(ctx context.Context) ([]audit.Event, error)
	AddOutbox(ctx context.Context, item store.OutboxMessage) error
	PendingOutbox(ctx context.Context) ([]store.OutboxMessage, error)
}

type Config struct {
	RoleMappings       map[string]auth.Role
	HTTPClient         *http.Client
	Allocation         allocationprovider.Provider
	DNS                dnsprovider.Provider
	Network            networkprovider.Provider
	IPAM               ipamprovider.Provider
	ProvisioningDomain string
	TalosFactoryURL    string
}

type Service struct {
	repo               repository
	cfg                Config
	allocation         allocationprovider.Provider
	dns                dnsprovider.Provider
	network            networkprovider.Provider
	ipam               ipamprovider.Provider
	talosFactory       *artifacts.TalosFactoryClient
	provisioningDomain string
}

type Actor struct {
	Subject   string
	Role      auth.Role
	SiteRoles map[string]auth.Role
}

type CreateSiteInput struct {
	Name   string
	Slug   string
	Labels map[string]string
}

type CreateMachineInput struct {
	SiteID            string
	Hostname          string
	SerialNumber      string
	AssetTag          string
	Architecture      string
	Labels            map[string]string
	Interfaces        []machine.Interface
	ReplaceInterfaces bool
	Lifecycle         machine.State
	BMC               *machine.BMC
}

type StartWorkflowInput struct {
	MachineID   string
	Type        workflow.Type
	Reason      string
	Action      string
	Command     string
	ImageRef    string
	ProfileRef  string
	NetworkID   string
	BootSource  machine.BootSource
	MediaURL    string
	RequestedBy string
}

type RegisterAgentInput struct {
	SiteID       string
	AgentName    string
	Version      string
	Capabilities []string
}

type CreateNetworkInput struct {
	SiteID     string
	Name       string
	CIDR       string
	Gateway    string
	DNS        []string
	RangeStart string
	RangeEnd   string
	VLANID     *int
	Purpose    string
}

type CreateArtifactInput struct {
	Ref      string
	Name     string
	Backend  provisioning.ArtifactBackend
	BaseURL  string
	Bucket   string
	Prefix   string
	Upstream *provisioning.UpstreamSpec
}

type CreateImageInput struct {
	Ref          string
	Name         string
	Architecture string
	OSFamily     provisioning.OSFamily
	ArtifactRef  string
	KernelPath   string
	InitrdPath   string
	Stage2Path   string
	KernelArgs   string
}

type CreateProfileInput struct {
	Ref                 string
	Name                string
	CloudConfigTemplate string
}

type CreateIntegrationJobInput struct {
	Name      string
	SiteID    string
	MachineID string
	Kind      integrationjob.Kind
	Provider  integrationjob.Provider
	Endpoint  string
}

type ListIPAllocationsInput struct {
	NetworkID string
	MachineID string
}

type AllocateMachinesInput struct {
	SiteID       string
	Count        int
	Labels       map[string]string
	Architecture string
	MinMemoryMiB int
	MinDiskBytes int64
	NetworkID    string
}

const staleHeartbeatThreshold = 5 * time.Minute
const workflowLeaseTTL = 2 * time.Minute

func NewService(repo repository, cfg Config) *Service {
	allocation := cfg.Allocation
	if allocation == nil {
		allocation = allocationprovider.NewBuiltin(repo)
	}
	network := cfg.Network
	if network == nil {
		network = networkprovider.NewBuiltin(repo)
	}
	provisioningDomain := cfg.ProvisioningDomain
	if provisioningDomain == "" {
		provisioningDomain = "provisioning.sprout.local"
	}
	ipam := cfg.IPAM
	if ipam == nil {
		ipam = ipamprovider.NewBuiltin(repo)
	}
	return &Service{
		repo:               repo,
		cfg:                cfg,
		allocation:         allocation,
		dns:                cfg.DNS,
		network:            network,
		ipam:               ipam,
		provisioningDomain: provisioningDomain,
	}
}

func (s *Service) ResolveActor(claims auth.Claims) Actor {
	return Actor{
		Subject:   claims.Subject,
		Role:      auth.ResolveRole(claims, s.cfg.RoleMappings),
		SiteRoles: auth.ResolveSiteRoles(claims),
	}
}

func (s *Service) ListSites(ctx context.Context, actor Actor) ([]site.Site, error) {
	items, err := s.repo.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	items = s.filterSitesByActor(actor, items)
	if len(items) == 0 && !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return items, nil
}

func (s *Service) GetSite(ctx context.Context, actor Actor, siteID string) (site.Site, error) {
	item, err := s.repo.GetSite(ctx, siteID)
	if err != nil {
		return site.Site{}, err
	}
	if err := s.requireSitePermission(actor, item.ID, auth.PermissionRead); err != nil {
		return site.Site{}, err
	}
	return item, nil
}

func (s *Service) CreateNetwork(ctx context.Context, actor Actor, input CreateNetworkInput) (corenetwork.Network, error) {
	if err := s.requireSitePermission(actor, input.SiteID, auth.PermissionWrite); err != nil {
		return corenetwork.Network{}, err
	}
	if _, err := s.repo.GetSite(ctx, input.SiteID); err != nil {
		return corenetwork.Network{}, fmt.Errorf("get site: %w", err)
	}

	purpose := input.Purpose
	if purpose == "" {
		purpose = corenetwork.PurposeProvisioning
	}
	now := time.Now().UTC()
	item := corenetwork.Network{
		ID:         uuid.NewString(),
		SiteID:     input.SiteID,
		Name:       input.Name,
		CIDR:       input.CIDR,
		Gateway:    input.Gateway,
		DNS:        append([]string(nil), input.DNS...),
		RangeStart: input.RangeStart,
		RangeEnd:   input.RangeEnd,
		VLANID:     input.VLANID,
		Purpose:    purpose,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.network.CreateNetwork(ctx, item); err != nil {
		return corenetwork.Network{}, err
	}
	s.writeAudit(ctx, actor, "network", item.ID, "network.created", "succeeded", map[string]string{
		"siteId":  item.SiteID,
		"purpose": item.Purpose,
	})
	return item, nil
}

func (s *Service) GetNetwork(ctx context.Context, actor Actor, networkID string) (corenetwork.Network, error) {
	item, err := s.network.GetNetwork(ctx, networkID)
	if err != nil {
		return corenetwork.Network{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return corenetwork.Network{}, err
	}
	return item, nil
}

func (s *Service) ListNetworks(ctx context.Context, actor Actor, siteID string) ([]corenetwork.Network, error) {
	if siteID != "" {
		if err := s.requireSitePermission(actor, siteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.network.ListNetworks(ctx, siteID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.network.ListNetworks(ctx, "")
}

func (s *Service) ListIPAllocations(ctx context.Context, actor Actor, input ListIPAllocationsInput) ([]corenetwork.IPAllocation, error) {
	if input.MachineID != "" {
		host, err := s.repo.GetMachine(ctx, input.MachineID)
		if err != nil {
			return nil, err
		}
		if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionRead); err != nil {
			return nil, err
		}
	}
	if input.NetworkID != "" {
		network, err := s.network.GetNetwork(ctx, input.NetworkID)
		if err != nil {
			return nil, err
		}
		if err := s.requireSitePermission(actor, network.SiteID, auth.PermissionRead); err != nil {
			return nil, err
		}
	}
	if input.NetworkID == "" && input.MachineID == "" && !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.ipam.List(ctx, input.NetworkID, input.MachineID)
}

func (s *Service) AllocateMachines(ctx context.Context, actor Actor, input AllocateMachinesInput) ([]coreallocation.Match, error) {
	if err := s.requireSitePermission(actor, input.SiteID, auth.PermissionOperate); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetSite(ctx, input.SiteID); err != nil {
		return nil, err
	}
	count := input.Count
	if count <= 0 {
		count = 1
	}
	return s.allocation.Allocate(ctx, coreallocation.Request{
		SiteID:       input.SiteID,
		Count:        count,
		Labels:       cloneMap(input.Labels),
		Architecture: input.Architecture,
		MinMemoryMiB: input.MinMemoryMiB,
		MinDiskBytes: input.MinDiskBytes,
		NetworkID:    input.NetworkID,
	})
}

func (s *Service) CreateSite(ctx context.Context, actor Actor, input CreateSiteInput) (site.Site, error) {
	if !auth.Allowed(actor.Role, auth.PermissionAdmin) {
		return site.Site{}, ErrForbidden
	}

	now := time.Now().UTC()
	item := site.Site{
		ID:         uuid.NewString(),
		Name:       input.Name,
		Slug:       input.Slug,
		Status:     site.StatusActive,
		Labels:     cloneMap(input.Labels),
		AgentCount: 0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if item.Labels == nil {
		item.Labels = map[string]string{}
	}
	if err := s.repo.CreateSite(ctx, item); err != nil {
		return site.Site{}, err
	}
	s.writeAudit(ctx, actor, "site", item.ID, "site.created", "succeeded", map[string]string{"slug": item.Slug})
	return item, nil
}

func (s *Service) CreateMachine(ctx context.Context, actor Actor, input CreateMachineInput) (machine.Machine, error) {
	if err := s.requireSitePermission(actor, input.SiteID, auth.PermissionWrite); err != nil {
		return machine.Machine{}, err
	}
	if _, err := s.repo.GetSite(ctx, input.SiteID); err != nil {
		return machine.Machine{}, fmt.Errorf("get site: %w", err)
	}
	now := time.Now().UTC()
	state := input.Lifecycle
	if state == "" {
		state = machine.StateDiscovered
	}
	item := machine.Machine{
		ID:             uuid.NewString(),
		SiteID:         input.SiteID,
		Hostname:       input.Hostname,
		SerialNumber:   input.SerialNumber,
		AssetTag:       input.AssetTag,
		Architecture:   input.Architecture,
		LifecycleState: state,
		PowerState:     machine.PowerStateUnknown,
		Labels:         cloneMap(input.Labels),
		Interfaces:     cloneInterfaces(input.Interfaces),
		BMC:            input.BMC,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if item.Labels == nil {
		item.Labels = map[string]string{}
	}
	if err := s.repo.CreateMachine(ctx, item); err != nil {
		return machine.Machine{}, err
	}
	s.writeAudit(ctx, actor, "machine", item.ID, "machine.created", "succeeded", map[string]string{"siteId": item.SiteID})
	return item, nil
}

func (s *Service) CreateArtifact(ctx context.Context, actor Actor, input CreateArtifactInput) (provisioning.Artifact, error) {
	if !auth.Allowed(actor.Role, auth.PermissionWrite) {
		return provisioning.Artifact{}, ErrForbidden
	}
	var upstreamCopy *provisioning.UpstreamSpec
	if input.Upstream != nil {
		if err := artifacts.ValidateUpstreamSpec(input.Upstream); err != nil {
			return provisioning.Artifact{}, err
		}
		copied := *input.Upstream
		copied.OSFamily = provisioning.OSFamily(strings.ToLower(strings.TrimSpace(string(copied.OSFamily))))
		if copied.Architecture != "" {
			arch, err := artifacts.NormalizeArch(copied.Architecture)
			if err != nil {
				return provisioning.Artifact{}, err
			}
			copied.Architecture = arch
		}
		upstreamCopy = &copied
	}
	now := time.Now().UTC()
	item := provisioning.Artifact{
		ID:        uuid.NewString(),
		Ref:       input.Ref,
		Name:      input.Name,
		Backend:   input.Backend,
		BaseURL:   input.BaseURL,
		Bucket:    input.Bucket,
		Prefix:    input.Prefix,
		Upstream:  upstreamCopy,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateArtifact(ctx, item); err != nil {
		return provisioning.Artifact{}, err
	}
	s.writeAudit(ctx, actor, "artifact", item.ID, "artifact.created", "succeeded", map[string]string{"ref": item.Ref})
	return item, nil
}

func (s *Service) ListArtifacts(ctx context.Context, actor Actor) ([]provisioning.Artifact, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListArtifacts(ctx)
}

func (s *Service) GetArtifact(ctx context.Context, actor Actor, artifactID string) (provisioning.Artifact, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return provisioning.Artifact{}, ErrForbidden
	}
	return s.repo.GetArtifact(ctx, artifactID)
}

func (s *Service) ListImagePresets(_ context.Context, actor Actor, osFamily string) ([]provisioning.ImagePreset, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	if strings.TrimSpace(osFamily) != "" {
		if err := artifacts.ValidateOSFamily(provisioning.OSFamily(osFamily)); err != nil {
			return nil, err
		}
	}
	return artifacts.Presets(provisioning.OSFamily(osFamily)), nil
}

func (s *Service) ListTalosVersions(ctx context.Context, actor Actor) ([]string, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.talosFactoryClient().Versions(ctx)
}

func (s *Service) ListTalosExtensions(ctx context.Context, actor Actor, version string) ([]artifacts.TalosExtension, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.talosFactoryClient().OfficialExtensions(ctx, version)
}

func (s *Service) talosFactoryClient() *artifacts.TalosFactoryClient {
	if s.talosFactory != nil {
		return s.talosFactory
	}
	return artifacts.NewTalosFactoryClient(s.cfg.TalosFactoryURL, s.cfg.HTTPClient)
}

func (s *Service) CreateImage(ctx context.Context, actor Actor, input CreateImageInput) (provisioning.Image, error) {
	if !auth.Allowed(actor.Role, auth.PermissionWrite) {
		return provisioning.Image{}, ErrForbidden
	}
	if strings.TrimSpace(string(input.OSFamily)) != "" {
		if err := artifacts.ValidateOSFamily(input.OSFamily); err != nil {
			return provisioning.Image{}, err
		}
	}
	if _, err := s.repo.GetArtifactByRef(ctx, input.ArtifactRef); err != nil {
		return provisioning.Image{}, fmt.Errorf("get artifact by ref: %w", err)
	}
	now := time.Now().UTC()
	item := provisioning.Image{
		ID:           uuid.NewString(),
		Ref:          input.Ref,
		Name:         input.Name,
		Architecture: input.Architecture,
		OSFamily:     provisioning.OSFamily(strings.ToLower(strings.TrimSpace(string(input.OSFamily)))),
		ArtifactRef:  input.ArtifactRef,
		KernelPath:   input.KernelPath,
		InitrdPath:   input.InitrdPath,
		Stage2Path:   input.Stage2Path,
		KernelArgs:   input.KernelArgs,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateImage(ctx, item); err != nil {
		return provisioning.Image{}, err
	}
	s.writeAudit(ctx, actor, "image", item.ID, "image.created", "succeeded", map[string]string{"ref": item.Ref})
	return item, nil
}

func (s *Service) ListImages(ctx context.Context, actor Actor) ([]provisioning.Image, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListImages(ctx)
}

func (s *Service) GetImage(ctx context.Context, actor Actor, imageID string) (provisioning.Image, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return provisioning.Image{}, ErrForbidden
	}
	return s.repo.GetImage(ctx, imageID)
}

func (s *Service) CreateProfile(ctx context.Context, actor Actor, input CreateProfileInput) (provisioning.Profile, error) {
	if !auth.Allowed(actor.Role, auth.PermissionWrite) {
		return provisioning.Profile{}, ErrForbidden
	}
	now := time.Now().UTC()
	item := provisioning.Profile{
		ID:                  uuid.NewString(),
		Ref:                 input.Ref,
		Name:                input.Name,
		CloudConfigTemplate: input.CloudConfigTemplate,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.repo.CreateProfile(ctx, item); err != nil {
		return provisioning.Profile{}, err
	}
	s.writeAudit(ctx, actor, "profile", item.ID, "profile.created", "succeeded", map[string]string{"ref": item.Ref})
	return item, nil
}

func (s *Service) ListProfiles(ctx context.Context, actor Actor) ([]provisioning.Profile, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListProfiles(ctx)
}

func (s *Service) GetProfile(ctx context.Context, actor Actor, profileID string) (provisioning.Profile, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return provisioning.Profile{}, ErrForbidden
	}
	return s.repo.GetProfile(ctx, profileID)
}

func (s *Service) ListMachines(ctx context.Context, actor Actor, siteID string) ([]machine.Machine, error) {
	if siteID != "" {
		if err := s.requireSitePermission(actor, siteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListMachines(ctx, siteID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListMachines(ctx, "")
}

func (s *Service) GetMachine(ctx context.Context, actor Actor, machineID string) (machine.Machine, error) {
	item, err := s.repo.GetMachine(ctx, machineID)
	if err != nil {
		return machine.Machine{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return machine.Machine{}, err
	}
	return item, nil
}

func (s *Service) UpdateMachine(ctx context.Context, actor Actor, machineID string, input CreateMachineInput) (machine.Machine, error) {
	item, err := s.repo.GetMachine(ctx, machineID)
	if err != nil {
		return machine.Machine{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionWrite); err != nil {
		return machine.Machine{}, err
	}
	if input.Hostname != "" {
		item.Hostname = input.Hostname
	}
	if input.AssetTag != "" {
		item.AssetTag = input.AssetTag
	}
	if len(input.Labels) > 0 {
		item.Labels = cloneMap(input.Labels)
	}
	if input.BMC != nil {
		item.BMC = input.BMC
	}
	if input.ReplaceInterfaces {
		item.Interfaces = cloneInterfaces(input.Interfaces)
	}
	item.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateMachine(ctx, item); err != nil {
		return machine.Machine{}, err
	}
	s.writeAudit(ctx, actor, "machine", item.ID, "machine.updated", "succeeded", nil)
	return item, nil
}

func (s *Service) RegisterAgent(ctx context.Context, token string, input RegisterAgentInput, expectedToken string) (site.Agent, error) {
	if token != expectedToken {
		return site.Agent{}, fmt.Errorf("registration token rejected")
	}
	siteRecord, err := s.repo.GetSite(ctx, input.SiteID)
	if err != nil {
		return site.Agent{}, fmt.Errorf("get site: %w", err)
	}
	now := time.Now().UTC()
	agentID := uuid.NewString()
	item := site.Agent{
		ID:           agentID,
		SiteID:       siteRecord.ID,
		SiteSlug:     siteRecord.Slug,
		AgentName:    input.AgentName,
		Version:      input.Version,
		Subject:      messaging.SiteAgentAssignmentSubject(siteRecord.Slug, agentID),
		Status:       site.AgentStatusRegistered,
		Capabilities: append([]string(nil), input.Capabilities...),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateAgent(ctx, item); err != nil {
		return site.Agent{}, err
	}
	siteRecord.AgentCount++
	siteRecord.UpdatedAt = now
	if err := s.repo.UpdateSite(ctx, siteRecord); err != nil {
		return site.Agent{}, err
	}
	_ = s.repo.CreateAuditEvent(ctx, audit.Event{
		ID:           uuid.NewString(),
		ActorType:    "agent",
		ActorID:      item.ID,
		ResourceType: "site",
		ResourceID:   siteRecord.ID,
		Action:       "agent.registered",
		Timestamp:    now,
		Outcome:      "succeeded",
		Metadata:     map[string]string{"agentName": item.AgentName},
	})
	return item, nil
}

func (s *Service) ListAgents(ctx context.Context, actor Actor, siteID string) ([]site.Agent, error) {
	if siteID != "" {
		if err := s.requireSitePermission(actor, siteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListAgents(ctx, siteID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListAgents(ctx, "")
}

func (s *Service) GetAgent(ctx context.Context, actor Actor, agentID string) (site.Agent, error) {
	item, err := s.repo.GetAgent(ctx, agentID)
	if err != nil {
		return site.Agent{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return site.Agent{}, err
	}
	return item, nil
}

func (s *Service) StartWorkflow(ctx context.Context, actor Actor, input StartWorkflowInput) (workflow.Run, error) {
	host, err := s.repo.GetMachine(ctx, input.MachineID)
	if err != nil {
		return workflow.Run{}, fmt.Errorf("get machine: %w", err)
	}
	originalHost := host
	if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionOperate); err != nil {
		return workflow.Run{}, err
	}
	siteRecord, err := s.repo.GetSite(ctx, host.SiteID)
	if err != nil {
		return workflow.Run{}, fmt.Errorf("get site: %w", err)
	}
	if err := validateBMCWorkflow(host, input); err != nil {
		return workflow.Run{}, err
	}
	selectedAgent, err := s.selectCapableAgent(ctx, siteRecord.ID, input.Type, input.Action)
	if err != nil {
		return workflow.Run{}, err
	}
	var image *provisioning.Image
	var profile *provisioning.Profile
	var artifact *provisioning.Artifact
	var provisioningContext *messaging.ProvisioningContext
	cleanup := make([]func(context.Context), 0, 2)
	defer func() {
		if err == nil {
			return
		}
		if originalHost.ID != "" {
			_ = s.repo.UpdateMachine(ctx, originalHost)
		}
		for idx := len(cleanup) - 1; idx >= 0; idx-- {
			cleanup[idx](ctx)
		}
	}()
	if input.Type == workflow.TypeProvision {
		resolvedImage, resolvedProfile, resolvedArtifact, err := s.resolveProvisioningResources(ctx, input.ImageRef, input.ProfileRef)
		if err != nil {
			return workflow.Run{}, err
		}
		provisioningInterface, err := selectProvisioningInterface(host)
		if err != nil {
			return workflow.Run{}, err
		}
		network, err := s.resolveProvisioningNetwork(ctx, host.SiteID, input.NetworkID)
		if err != nil {
			return workflow.Run{}, err
		}
		allocation, hadAllocation, err := s.ensureProvisioningAllocation(ctx, host, network.ID, provisioningInterface.MACAddress)
		if err != nil {
			return workflow.Run{}, err
		}
		if !hadAllocation {
			cleanup = append(cleanup, func(ctx context.Context) { _ = s.ipam.Release(ctx, network.ID, host.ID) })
		}
		image = resolvedImage
		profile = resolvedProfile
		artifact = resolvedArtifact
		provisioningContext = &messaging.ProvisioningContext{
			NetworkID:          network.ID,
			CIDR:               network.CIDR,
			Gateway:            network.Gateway,
			DNS:                append([]string(nil), network.DNS...),
			IPAddress:          allocation.IPAddress,
			MACAddress:         allocation.MACAddress,
			ProvisioningDomain: s.provisioningDomain,
		}
		if s.dns != nil {
			record := dnsprovider.Record{
				SiteID:    host.SiteID,
				MachineID: host.ID,
				Zone:      s.provisioningDomain,
				Hostname:  provisioningHostname(host),
				Address:   allocation.IPAddress,
			}
			if err := s.dns.EnsureRecord(ctx, record); err != nil {
				return workflow.Run{}, err
			}
			cleanup = append(cleanup, func(ctx context.Context) { _ = s.dns.DeleteRecord(ctx, record.Zone, record.Hostname) })
		}
	}

	nextState, err := desiredStateForWorkflow(host.LifecycleState, input.Type)
	if err != nil {
		return workflow.Run{}, err
	}
	host.LifecycleState = nextState
	host.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateMachine(ctx, host); err != nil {
		return workflow.Run{}, fmt.Errorf("update machine: %w", err)
	}

	now := time.Now().UTC()
	leaseExpiresAt := now.Add(workflowLeaseTTL)
	run := workflow.Run{
		ID:              uuid.NewString(),
		MachineID:       host.ID,
		SiteID:          host.SiteID,
		Type:            input.Type,
		Status:          workflow.StatusPending,
		RequestedBy:     actor.Subject,
		AssignedAgentID: selectedAgent.ID,
		LeaseExpiresAt:  &leaseExpiresAt,
		Input: map[string]string{
			"reason":     input.Reason,
			"action":     input.Action,
			"command":    input.Command,
			"imageRef":   input.ImageRef,
			"profileRef": input.ProfileRef,
			"networkId":  input.NetworkID,
			"bootSource": string(input.BootSource),
			"mediaUrl":   input.MediaURL,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if provisioningContext != nil {
		run.Input["networkId"] = provisioningContext.NetworkID
		run.Input["ipAddress"] = provisioningContext.IPAddress
		run.Input["macAddress"] = provisioningContext.MACAddress
		run.Input["dns"] = strings.Join(provisioningContext.DNS, ",")
		run.Input["provisioningDomain"] = provisioningContext.ProvisioningDomain
	}
	if err := s.repo.CreateWorkflow(ctx, run); err != nil {
		return workflow.Run{}, fmt.Errorf("create workflow: %w", err)
	}
	if err := s.repo.AddWorkflowEvent(ctx, workflow.Event{
		ID:         uuid.NewString(),
		WorkflowID: run.ID,
		Status:     workflow.StatusPending,
		Message:    "workflow accepted",
		CreatedAt:  now,
	}); err != nil {
		return workflow.Run{}, fmt.Errorf("add workflow event: %w", err)
	}

	messageID := uuid.NewString()
	payload, err := messaging.EncodeEnvelope(messaging.NewEnvelope("workflow.assignment", messaging.EnvelopeMetadata{
		CorrelationID:  run.ID,
		IdempotencyKey: messageID,
		SiteID:         run.SiteID,
		AgentID:        selectedAgent.ID,
	}, messaging.Assignment{
		WorkflowID:   run.ID,
		MachineID:    run.MachineID,
		SiteID:       run.SiteID,
		Type:         run.Type,
		RequestedBy:  actor.Subject,
		Machine:      host,
		Input:        run.Input,
		Image:        image,
		Profile:      profile,
		Artifact:     artifact,
		Provisioning: provisioningContext,
	}))
	if err != nil {
		return workflow.Run{}, fmt.Errorf("marshal assignment: %w", err)
	}
	if err := s.repo.AddOutbox(ctx, store.OutboxMessage{
		ID:        messageID,
		Subject:   messaging.SiteAgentAssignmentSubject(siteRecord.Slug, selectedAgent.ID),
		Payload:   payload,
		CreatedAt: now,
	}); err != nil {
		return workflow.Run{}, fmt.Errorf("create outbox: %w", err)
	}

	s.writeAudit(ctx, actor, "workflow", run.ID, "workflow.requested", "succeeded", map[string]string{
		"machineId": host.ID,
		"type":      string(run.Type),
	})

	return run, nil
}

func (s *Service) ListWorkflows(ctx context.Context, actor Actor, machineID string) ([]workflow.Run, error) {
	if machineID != "" {
		host, err := s.repo.GetMachine(ctx, machineID)
		if err != nil {
			return nil, err
		}
		if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListWorkflows(ctx, machineID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListWorkflows(ctx, "")
}

func (s *Service) GetWorkflow(ctx context.Context, workflowID string) (workflow.Run, error) {
	return s.repo.GetWorkflow(ctx, workflowID)
}

func (s *Service) ListWorkflowEvents(ctx context.Context, actor Actor, workflowID string) ([]workflow.Event, error) {
	run, err := s.repo.GetWorkflow(ctx, workflowID)
	if err != nil {
		return nil, err
	}
	if err := s.requireSitePermission(actor, run.SiteID, auth.PermissionRead); err != nil {
		return nil, err
	}
	return s.repo.ListWorkflowEvents(ctx, workflowID)
}

func (s *Service) ListAuditEvents(ctx context.Context, actor Actor) ([]audit.Event, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListAuditEvents(ctx)
}

func (s *Service) ListDiscoveries(ctx context.Context, actor Actor, siteID string) ([]discovery.Record, error) {
	if siteID != "" {
		if err := s.requireSitePermission(actor, siteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListDiscoveries(ctx, siteID)
	}
	items, err := s.repo.ListDiscoveries(ctx, "")
	if err != nil {
		return nil, err
	}
	items = s.filterDiscoveriesByActor(actor, items)
	if len(items) == 0 && !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return items, nil
}

func (s *Service) GetDiscovery(ctx context.Context, actor Actor, discoveryID string) (discovery.Record, error) {
	item, err := s.repo.GetDiscovery(ctx, discoveryID)
	if err != nil {
		return discovery.Record{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return discovery.Record{}, err
	}
	return item, nil
}

func (s *Service) AcceptDiscovery(ctx context.Context, actor Actor, discoveryID string) (machine.Machine, error) {
	record, err := s.repo.GetDiscovery(ctx, discoveryID)
	if err != nil {
		return machine.Machine{}, err
	}
	if err := s.requireSitePermission(actor, record.SiteID, auth.PermissionWrite); err != nil {
		return machine.Machine{}, err
	}
	if record.Status != discovery.StatusPending {
		return machine.Machine{}, fmt.Errorf("discovery %s is not pending", discoveryID)
	}

	now := time.Now().UTC()
	item := machine.Machine{
		ID:             uuid.NewString(),
		SiteID:         record.SiteID,
		Hostname:       record.Hostname,
		SerialNumber:   record.SerialNumber,
		Architecture:   record.Architecture,
		LifecycleState: machine.StateEnlisted,
		PowerState:     machine.PowerStateUnknown,
		Labels:         map[string]string{},
		Interfaces:     append([]machine.Interface(nil), record.Interfaces...),
		Disks:          append([]machine.Disk(nil), record.Disks...),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.CreateMachine(ctx, item); err != nil {
		return machine.Machine{}, fmt.Errorf("create machine from discovery: %w", err)
	}

	record.Status = discovery.StatusAccepted
	record.AcceptedMachineID = item.ID
	record.UpdatedAt = now
	if err := s.repo.UpdateDiscovery(ctx, record); err != nil {
		return machine.Machine{}, fmt.Errorf("update discovery: %w", err)
	}

	s.writeAudit(ctx, actor, "machine", item.ID, "machine.created_from_discovery", "succeeded", map[string]string{
		"discoveryId": discoveryID,
	})
	s.writeAudit(ctx, actor, "discovery", discoveryID, "discovery.accepted", "succeeded", map[string]string{
		"machineId": item.ID,
	})
	return item, nil
}

func (s *Service) HandleDiscoveryReport(ctx context.Context, report messaging.DiscoveryReport) error {
	if _, err := s.repo.GetSite(ctx, report.SiteID); err != nil {
		return fmt.Errorf("get site: %w", err)
	}
	if report.AgentID != "" {
		if _, err := s.repo.GetAgent(ctx, report.AgentID); err != nil {
			return fmt.Errorf("get agent: %w", err)
		}
	}
	now := time.Now().UTC()
	item := discovery.Record{
		ID:           uuid.NewString(),
		SiteID:       report.SiteID,
		AgentID:      report.AgentID,
		Source:       report.Source,
		Hostname:     report.Hostname,
		SerialNumber: report.SerialNumber,
		Architecture: report.Architecture,
		Interfaces:   append([]machine.Interface(nil), report.Interfaces...),
		Disks:        append([]machine.Disk(nil), report.Disks...),
		Status:       discovery.StatusPending,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateDiscovery(ctx, item); err != nil {
		return fmt.Errorf("create discovery: %w", err)
	}
	_ = s.repo.CreateAuditEvent(ctx, audit.Event{
		ID:           uuid.NewString(),
		ActorType:    "agent",
		ActorID:      report.AgentID,
		ResourceType: "discovery",
		ResourceID:   item.ID,
		Action:       "discovery.reported",
		Timestamp:    now,
		Outcome:      "succeeded",
		Metadata: map[string]string{
			"siteId": report.SiteID,
			"source": report.Source,
		},
	})
	return nil
}

func (s *Service) GetSiteHealth(ctx context.Context, actor Actor, siteID string) (site.Health, error) {
	if err := s.requireSitePermission(actor, siteID, auth.PermissionRead); err != nil {
		return site.Health{}, err
	}
	siteRecord, err := s.repo.GetSite(ctx, siteID)
	if err != nil {
		return site.Health{}, err
	}
	agents, err := s.repo.ListAgents(ctx, siteID)
	if err != nil {
		return site.Health{}, err
	}
	discoveries, err := s.repo.ListDiscoveries(ctx, siteID)
	if err != nil {
		return site.Health{}, err
	}

	health := site.Health{
		SiteID: siteID,
		Status: siteRecord.Status,
	}
	now := time.Now().UTC()
	for _, agent := range agents {
		health.RegisteredAgents++
		if agent.LastHeartbeatAt.IsZero() {
			health.StaleAgents++
			continue
		}
		if health.LastHeartbeatAt.IsZero() || agent.LastHeartbeatAt.After(health.LastHeartbeatAt) {
			health.LastHeartbeatAt = agent.LastHeartbeatAt
		}
		if now.Sub(agent.LastHeartbeatAt) <= staleHeartbeatThreshold {
			health.ActiveAgents++
			continue
		}
		health.StaleAgents++
	}
	for _, item := range discoveries {
		if item.Status == discovery.StatusPending {
			health.PendingDiscoveries++
		}
	}
	if health.RegisteredAgents > 0 && health.ActiveAgents == 0 {
		health.Status = site.StatusDegraded
	} else if health.ActiveAgents > 0 {
		health.Status = site.StatusActive
	}
	return health, nil
}

func (s *Service) Subscribe(bus messaging.Bus) error {
	if err := bus.Subscribe(messaging.WorkflowStatusSubject(), func(ctx context.Context, payload []byte) error {
		update, err := decodeEnvelopePayload[messaging.WorkflowStatus](payload)
		if err != nil {
			return err
		}
		return s.HandleWorkflowStatus(ctx, update)
	}); err != nil {
		return err
	}
	if err := bus.Subscribe("sprout.v1.site.*.discoveries", func(ctx context.Context, payload []byte) error {
		report, err := decodeEnvelopePayload[messaging.DiscoveryReport](payload)
		if err != nil {
			return err
		}
		return s.HandleDiscoveryReport(ctx, report)
	}); err != nil {
		return err
	}
	if err := bus.Subscribe(messaging.ArtifactSyncStatusSubject(), func(ctx context.Context, payload []byte) error {
		update, err := decodeEnvelopePayload[messaging.ArtifactSyncStatus](payload)
		if err != nil {
			return err
		}
		return s.HandleArtifactSyncStatus(ctx, update)
	}); err != nil {
		return err
	}
	return bus.Subscribe("sprout.v1.site.*.heartbeats", func(ctx context.Context, payload []byte) error {
		heartbeat, err := decodeEnvelopePayload[messaging.Heartbeat](payload)
		if err != nil {
			return err
		}
		return s.HandleHeartbeat(ctx, heartbeat)
	})
}

func (s *Service) HandleHeartbeat(ctx context.Context, heartbeat messaging.Heartbeat) error {
	agentRecord, err := s.repo.GetAgent(ctx, heartbeat.AgentID)
	if err != nil {
		return err
	}
	agentRecord.Status = site.AgentStatusActive
	agentRecord.LastHeartbeatAt = heartbeat.Timestamp
	agentRecord.UpdatedAt = heartbeat.Timestamp
	return s.repo.UpdateAgent(ctx, agentRecord)
}

func (s *Service) HandleWorkflowStatus(ctx context.Context, update messaging.WorkflowStatus) error {
	run, err := s.repo.GetWorkflow(ctx, update.WorkflowID)
	if err != nil {
		return err
	}
	host, err := s.repo.GetMachine(ctx, update.MachineID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	run.Status = update.Status
	if run.AssignedAgentID == "" {
		run.AssignedAgentID = update.AgentID
	}
	run.ResultSummary = update.ResultSummary
	run.UpdatedAt = now
	if update.Status == workflow.StatusRunning && run.StartedAt == nil {
		run.StartedAt = &now
	}
	if update.Status == workflow.StatusRunning {
		leaseExpiresAt := now.Add(workflowLeaseTTL)
		run.LeaseExpiresAt = &leaseExpiresAt
	}
	if update.Status == workflow.StatusSucceeded || update.Status == workflow.StatusFailed {
		run.CompletedAt = &now
		if run.StartedAt == nil {
			run.StartedAt = &now
		}
		run.LeaseExpiresAt = nil
	}
	if err := s.repo.UpdateWorkflow(ctx, run); err != nil {
		return err
	}
	if err := s.repo.AddWorkflowEvent(ctx, workflow.Event{
		ID:         uuid.NewString(),
		WorkflowID: run.ID,
		Status:     update.Status,
		Message:    update.ResultSummary,
		Details:    map[string]string{"agentId": update.AgentID},
		CreatedAt:  now,
	}); err != nil {
		return err
	}

	if update.LifecycleState != "" {
		host.LifecycleState = update.LifecycleState
	}
	if update.PowerState != "" {
		host.PowerState = update.PowerState
	}
	if len(update.Interfaces) > 0 {
		host.Interfaces = append([]machine.Interface(nil), update.Interfaces...)
	}
	if len(update.Disks) > 0 {
		host.Disks = append([]machine.Disk(nil), update.Disks...)
	}
	if update.HardwareTests != nil {
		if len(host.Interfaces) == 0 && len(update.HardwareTests.Interfaces) > 0 {
			host.Interfaces = append([]machine.Interface(nil), update.HardwareTests.Interfaces...)
		}
		if len(host.Disks) == 0 && len(update.HardwareTests.Disks) > 0 {
			host.Disks = append([]machine.Disk(nil), update.HardwareTests.Disks...)
		}
	}
	host.UpdatedAt = now
	if err := s.repo.UpdateMachine(ctx, host); err != nil {
		return err
	}
	if update.Type == workflow.TypeRelease && update.Status == workflow.StatusSucceeded {
		if s.dns != nil {
			zone := run.Input["provisioningDomain"]
			if zone == "" {
				zone = s.provisioningDomain
			}
			if err := s.dns.DeleteRecord(ctx, zone, provisioningHostname(host)); err != nil {
				return err
			}
		}
		allocations, err := s.ipam.List(ctx, "", host.ID)
		if err != nil {
			return err
		}
		for _, item := range allocations {
			if item.ReleasedAt == nil {
				if err := s.ipam.Release(ctx, item.NetworkID, host.ID); err != nil {
					return err
				}
			}
		}
	}

	outcome := "succeeded"
	if update.Status == workflow.StatusFailed {
		outcome = "failed"
	}
	_ = s.repo.CreateAuditEvent(ctx, audit.Event{
		ID:           uuid.NewString(),
		ActorType:    "agent",
		ActorID:      update.AgentID,
		ResourceType: "workflow",
		ResourceID:   run.ID,
		Action:       "workflow.status.updated",
		Timestamp:    now,
		Outcome:      outcome,
		Metadata: map[string]string{
			"status": string(update.Status),
			"type":   string(update.Type),
		},
	})
	_ = s.trackActionExecution(ctx, run, update, now)
	return nil
}

func desiredStateForWorkflow(current machine.State, kind workflow.Type) (machine.State, error) {
	switch kind {
	case workflow.TypeCommission:
		if err := machine.Transition(current, machine.StateCommissioning); err != nil {
			return "", err
		}
		return machine.StateCommissioning, nil
	case workflow.TypeProvision:
		fallthrough
	case workflow.TypeImage:
		if err := machine.Transition(current, machine.StateProvisioning); err != nil {
			return "", err
		}
		return machine.StateProvisioning, nil
	case workflow.TypePowerOn, workflow.TypePowerOff, workflow.TypePowerCycle, workflow.TypeBootSource, workflow.TypeDay2:
		return current, nil
	case workflow.TypeRelease:
		if err := machine.Transition(current, machine.StateReleasing); err != nil {
			return "", err
		}
		return machine.StateReleasing, nil
	default:
		return "", fmt.Errorf("unsupported workflow type %s", kind)
	}
}

func (s *Service) writeAudit(ctx context.Context, actor Actor, resourceType, resourceID, action, outcome string, metadata map[string]string) {
	_ = s.repo.CreateAuditEvent(ctx, audit.Event{
		ID:           uuid.NewString(),
		ActorType:    "human",
		ActorID:      actor.Subject,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Action:       action,
		Timestamp:    time.Now().UTC(),
		Outcome:      outcome,
		Metadata:     metadata,
	})
}

func cloneMap(input map[string]string) map[string]string {
	if len(input) == 0 {
		return nil
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func cloneInterfaces(input []machine.Interface) []machine.Interface {
	if len(input) == 0 {
		return nil
	}
	return append([]machine.Interface(nil), input...)
}

func (s *Service) selectCapableAgent(ctx context.Context, siteID string, kind workflow.Type, action string) (site.Agent, error) {
	agents, err := s.repo.ListAgents(ctx, siteID)
	if err != nil {
		return site.Agent{}, fmt.Errorf("list agents: %w", err)
	}
	var selected *site.Agent
	for _, agent := range agents {
		for _, capability := range agent.Capabilities {
			if capability == string(kind) || (kind == workflow.TypeDay2 && capability == action) {
				candidate := agent
				if selected == nil || candidate.LastHeartbeatAt.After(selected.LastHeartbeatAt) {
					selected = &candidate
				}
			}
		}
	}
	if selected != nil {
		return *selected, nil
	}
	if kind == workflow.TypeDay2 {
		return site.Agent{}, fmt.Errorf("no capable agent registered for day2 action %s", action)
	}
	return site.Agent{}, fmt.Errorf("no capable agent registered for workflow type %s", kind)
}

func (s *Service) ensureProvisioningAllocation(ctx context.Context, host machine.Machine, networkID, macAddress string) (corenetwork.IPAllocation, bool, error) {
	existing, err := s.ipam.Get(ctx, host.ID, networkID)
	if err == nil {
		return existing, true, nil
	}
	allocation, err := s.ipam.Allocate(ctx, ipamprovider.AllocationRequest{
		NetworkID:  networkID,
		MachineID:  host.ID,
		MACAddress: macAddress,
		Hostname:   provisioningHostname(host),
	})
	if err != nil {
		return corenetwork.IPAllocation{}, false, err
	}
	return allocation, false, nil
}

func (s *Service) resolveProvisioningResources(ctx context.Context, imageRef, profileRef string) (*provisioning.Image, *provisioning.Profile, *provisioning.Artifact, error) {
	image, err := s.repo.GetImageByRef(ctx, imageRef)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("unknown image %q", imageRef)
	}
	profile, err := s.repo.GetProfileByRef(ctx, profileRef)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("unknown profile %q", profileRef)
	}
	artifact, err := s.repo.GetArtifactByRef(ctx, image.ArtifactRef)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("unknown artifact %q", image.ArtifactRef)
	}
	return &image, &profile, &artifact, nil
}

func (s *Service) resolveProvisioningNetwork(ctx context.Context, siteID, networkID string) (corenetwork.Network, error) {
	if networkID != "" {
		network, err := s.network.GetNetwork(ctx, networkID)
		if err != nil {
			return corenetwork.Network{}, err
		}
		if network.SiteID != siteID {
			return corenetwork.Network{}, fmt.Errorf("network %s does not belong to site %s", networkID, siteID)
		}
		return network, nil
	}

	networks, err := s.network.ListNetworks(ctx, siteID)
	if err != nil {
		return corenetwork.Network{}, err
	}
	provisioningNetworks := []corenetwork.Network{}
	for _, item := range networks {
		if item.Purpose == "" || item.Purpose == corenetwork.PurposeProvisioning {
			provisioningNetworks = append(provisioningNetworks, item)
		}
	}
	if len(provisioningNetworks) != 1 {
		return corenetwork.Network{}, fmt.Errorf("expected exactly one provisioning network for site %s", siteID)
	}
	return provisioningNetworks[0], nil
}

func selectProvisioningInterface(host machine.Machine) (machine.Interface, error) {
	for _, item := range host.Interfaces {
		if item.PXEEnabled && strings.TrimSpace(item.MACAddress) != "" {
			return item, nil
		}
	}
	return machine.Interface{}, fmt.Errorf("machine %s has no pxe-enabled interface", host.ID)
}

func provisioningHostname(host machine.Machine) string {
	if strings.TrimSpace(host.Hostname) != "" {
		return host.Hostname
	}
	return host.ID
}

func validateBMCWorkflow(host machine.Machine, input StartWorkflowInput) error {
	switch input.Type {
	case workflow.TypePowerOn, workflow.TypePowerOff, workflow.TypePowerCycle:
		return requireBMCCapabilities(host, "power-control")
	case workflow.TypeBootSource:
		if input.BootSource == "" {
			return fmt.Errorf("boot source is required")
		}
		if !validBootSource(input.BootSource) {
			return fmt.Errorf("unsupported boot source %q", input.BootSource)
		}
		return requireBMCCapabilities(host, "boot-source")
	case workflow.TypeImage:
		if input.BootSource != "" && !validBootSource(input.BootSource) {
			return fmt.Errorf("unsupported boot source %q", input.BootSource)
		}
		if err := requireBMCCapabilities(host, "virtual-media", "boot-source"); err != nil {
			return err
		}
		if strings.TrimSpace(input.MediaURL) == "" {
			return fmt.Errorf("media URL is required for image workflow")
		}
		return nil
	case workflow.TypeDay2:
		if strings.TrimSpace(input.Action) == "" {
			return fmt.Errorf("day2 action is required")
		}
		if input.Action == string(day2.ActionRemoteTask) && strings.TrimSpace(input.Command) == "" {
			return fmt.Errorf("remote task command is required")
		}
		return nil
	default:
		return nil
	}
}

func requireBMCCapabilities(host machine.Machine, required ...string) error {
	if host.BMC == nil {
		return fmt.Errorf("machine has no bmc endpoint")
	}
	for _, capability := range required {
		if !hasCapability(host.BMC.Capabilities, capability) {
			return fmt.Errorf("machine BMC does not support %s", capability)
		}
	}
	return nil
}

func hasCapability(capabilities []string, expected string) bool {
	for _, capability := range capabilities {
		if capability == expected {
			return true
		}
	}
	return false
}

func validBootSource(source machine.BootSource) bool {
	switch source {
	case machine.BootSourceDisk, machine.BootSourcePXE, machine.BootSourceVirtualMedia:
		return true
	default:
		return false
	}
}

func decodeEnvelopePayload[T any](payload []byte) (T, error) {
	envelope, err := messaging.DecodeEnvelope[T](payload)
	if err == nil && envelope.Metadata.SchemaVersion != "" {
		return envelope.Payload, nil
	}
	var item T
	if err := json.Unmarshal(payload, &item); err != nil {
		var zero T
		return zero, err
	}
	return item, nil
}
