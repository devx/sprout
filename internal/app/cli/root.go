package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/spf13/cobra"
)

type Config struct {
	BaseURL string
	Token   string
}

func NewRootCommand(cfg Config) *cobra.Command {
	client := &http.Client{}
	root := &cobra.Command{
		Use:   "sprout-cli",
		Short: "CLI for the Sprout headless MVP",
	}

	root.AddCommand(
		newSitesCommand(cfg, client),
		newNetworksCommand(cfg, client),
		newIPAllocationsCommand(cfg, client),
		newAgentsCommand(cfg, client),
		newArtifactsCommand(cfg, client),
		newImagesCommand(cfg, client),
		newProfilesCommand(cfg, client),
		newMachinesCommand(cfg, client),
		newWorkflowsCommand(cfg, client),
		newDiscoveriesCommand(cfg, client),
		newDay2ActionsCommand(cfg, client),
		newActionExecutionsCommand(cfg, client),
		newApprovalsCommand(cfg, client),
		newPolicyDecisionsCommand(cfg, client),
		newSyncJobsCommand(cfg, client),
		newIntegrationJobsCommand(cfg, client),
		newAuditCommand(cfg, client),
	)
	return root
}

func newNetworksCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "networks"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List networks",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			path := "/v1/networks"
			if siteID != "" {
				path += "?siteId=" + siteID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("site-id", "", "filter by site id")
	get := &cobra.Command{
		Use:   "get <network-id>",
		Short: "Get one network",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/networks/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a network definition",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			name, _ := cmd.Flags().GetString("name")
			cidr, _ := cmd.Flags().GetString("cidr")
			gateway, _ := cmd.Flags().GetString("gateway")
			dns, _ := cmd.Flags().GetStringSlice("dns")
			rangeStart, _ := cmd.Flags().GetString("range-start")
			rangeEnd, _ := cmd.Flags().GetString("range-end")
			vlanID, _ := cmd.Flags().GetInt("vlan-id")
			purpose, _ := cmd.Flags().GetString("purpose")
			payload := map[string]any{
				"siteId":     siteID,
				"name":       name,
				"cidr":       cidr,
				"gateway":    gateway,
				"dns":        dns,
				"rangeStart": rangeStart,
				"rangeEnd":   rangeEnd,
				"purpose":    purpose,
			}
			if cmd.Flags().Changed("vlan-id") {
				payload["vlanId"] = vlanID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/networks", payload, cmd.OutOrStdout())
		},
	}
	create.Flags().String("site-id", "", "site id")
	create.Flags().String("name", "", "network name")
	create.Flags().String("cidr", "", "network CIDR")
	create.Flags().String("gateway", "", "default gateway")
	create.Flags().StringSlice("dns", nil, "comma-separated DNS resolvers")
	create.Flags().String("range-start", "", "allocatable range start")
	create.Flags().String("range-end", "", "allocatable range end")
	create.Flags().Int("vlan-id", 0, "optional VLAN id")
	create.Flags().String("purpose", "provisioning", "network purpose")
	_ = create.MarkFlagRequired("site-id")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("cidr")
	_ = create.MarkFlagRequired("gateway")
	_ = create.MarkFlagRequired("range-start")
	_ = create.MarkFlagRequired("range-end")
	cmd.AddCommand(list, get, create)
	return cmd
}

func newIPAllocationsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "ip-allocations"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List IP allocations",
		RunE: func(cmd *cobra.Command, _ []string) error {
			networkID, _ := cmd.Flags().GetString("network-id")
			machineID, _ := cmd.Flags().GetString("machine-id")
			path := "/v1/ip-allocations"
			query := []string{}
			if networkID != "" {
				query = append(query, "networkId="+networkID)
			}
			if machineID != "" {
				query = append(query, "machineId="+machineID)
			}
			if len(query) > 0 {
				path += "?" + strings.Join(query, "&")
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("network-id", "", "filter by network id")
	list.Flags().String("machine-id", "", "filter by machine id")
	cmd.AddCommand(list)
	return cmd
}

func newSitesCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "sites"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List sites",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/sites", nil, cmd.OutOrStdout())
		},
	}
	get := &cobra.Command{
		Use:   "get <site-id>",
		Short: "Get one site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/sites/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a site",
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			slug, _ := cmd.Flags().GetString("slug")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/sites", map[string]string{
				"name": name,
				"slug": slug,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("name", "", "site display name")
	create.Flags().String("slug", "", "site slug")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("slug")
	health := &cobra.Command{
		Use:   "health <site-id>",
		Short: "Get site health",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/sites/"+args[0]+"/health", nil, cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(list, get, create, health)
	return cmd
}

func newAgentsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "agents"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List agents",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			path := "/v1/agents"
			if siteID != "" {
				path += "?siteId=" + siteID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("site-id", "", "filter by site id")
	get := &cobra.Command{
		Use:   "get <agent-id>",
		Short: "Get one agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/agents/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(list, get)
	return cmd
}

func newMachinesCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "machines"}

	create := &cobra.Command{
		Use:   "create",
		Short: "Create a machine",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			hostname, _ := cmd.Flags().GetString("hostname")
			architecture, _ := cmd.Flags().GetString("architecture")
			interfaceFlags, _ := cmd.Flags().GetStringArray("interface")
			interfaces, err := interfacesFromFlags(interfaceFlags)
			if err != nil {
				return err
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines", map[string]any{
				"siteId":       siteID,
				"hostname":     hostname,
				"architecture": architecture,
				"interfaces":   interfaces,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("site-id", "", "site id")
	create.Flags().String("hostname", "", "machine hostname")
	create.Flags().String("architecture", "", "machine architecture")
	create.Flags().StringArray("interface", nil, "machine interface in key=value form, e.g. id=iface-1,name=eth0,macAddress=52:54:00:12:34:56,pxeEnabled=true")
	_ = create.MarkFlagRequired("site-id")
	_ = create.MarkFlagRequired("architecture")

	list := &cobra.Command{
		Use:   "list",
		Short: "List machines",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			path := "/v1/machines"
			if siteID != "" {
				path += "?siteId=" + siteID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("site-id", "", "filter by site id")

	get := &cobra.Command{
		Use:   "get <machine-id>",
		Short: "Get one machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/machines/"+args[0], nil, cmd.OutOrStdout())
		},
	}

	commission := &cobra.Command{
		Use:   "commission <machine-id>",
		Short: "Start commissioning",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/commission", map[string]string{
				"reason": reason,
			}, cmd.OutOrStdout())
		},
	}
	commission.Flags().String("reason", "", "commission reason")

	provision := &cobra.Command{
		Use:   "provision <machine-id>",
		Short: "Start provisioning",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			imageRef, _ := cmd.Flags().GetString("image-ref")
			profileRef, _ := cmd.Flags().GetString("profile-ref")
			networkID, _ := cmd.Flags().GetString("network-id")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/provision", map[string]string{
				"reason":     reason,
				"imageRef":   imageRef,
				"profileRef": profileRef,
				"networkId":  networkID,
			}, cmd.OutOrStdout())
		},
	}
	provision.Flags().String("reason", "", "provision reason")
	provision.Flags().String("image-ref", "ubuntu-24.04", "image ref")
	provision.Flags().String("profile-ref", "default", "profile ref")
	provision.Flags().String("network-id", "", "network id")
	allocate := &cobra.Command{
		Use:   "allocate",
		Short: "Allocate machines matching constraints",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			count, _ := cmd.Flags().GetInt("count")
			architecture, _ := cmd.Flags().GetString("architecture")
			minMemoryMiB, _ := cmd.Flags().GetInt("min-memory-mib")
			labels, _ := cmd.Flags().GetStringSlice("label")
			payload := map[string]any{
				"siteId":       siteID,
				"count":        count,
				"architecture": architecture,
				"minMemoryMiB": minMemoryMiB,
				"labels":       labelsFromFlags(labels),
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machine-allocations", payload, cmd.OutOrStdout())
		},
	}
	allocate.Flags().String("site-id", "", "site id")
	allocate.Flags().Int("count", 1, "number of machines")
	allocate.Flags().String("architecture", "", "required architecture")
	allocate.Flags().Int("min-memory-mib", 0, "minimum memory in MiB")
	allocate.Flags().StringSlice("label", nil, "required label in key=value form")
	_ = allocate.MarkFlagRequired("site-id")

	image := &cobra.Command{
		Use:   "image <machine-id>",
		Short: "Boot installation media through BMC virtual media",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			mediaURL, _ := cmd.Flags().GetString("media-url")
			bootSource, _ := cmd.Flags().GetString("boot-source")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/image", map[string]string{
				"reason":     reason,
				"mediaUrl":   mediaURL,
				"bootSource": bootSource,
			}, cmd.OutOrStdout())
		},
	}
	image.Flags().String("reason", "", "imaging reason")
	image.Flags().String("media-url", "", "virtual media URL")
	image.Flags().String("boot-source", "virtual-media", "boot source")
	_ = image.MarkFlagRequired("media-url")

	powerOn := &cobra.Command{
		Use:   "power-on <machine-id>",
		Short: "Power on a machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/power-on", map[string]string{
				"reason": reason,
			}, cmd.OutOrStdout())
		},
	}
	powerOn.Flags().String("reason", "", "power on reason")

	powerOff := &cobra.Command{
		Use:   "power-off <machine-id>",
		Short: "Power off a machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/power-off", map[string]string{
				"reason": reason,
			}, cmd.OutOrStdout())
		},
	}
	powerOff.Flags().String("reason", "", "power off reason")

	powerCycle := &cobra.Command{
		Use:   "power-cycle <machine-id>",
		Short: "Power cycle a machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/power-cycle", map[string]string{
				"reason": reason,
			}, cmd.OutOrStdout())
		},
	}
	powerCycle.Flags().String("reason", "", "power cycle reason")
	bootSource := &cobra.Command{
		Use:   "boot-source <machine-id>",
		Short: "Set the one-time boot source on a machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			source, _ := cmd.Flags().GetString("boot-source")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/boot-source", map[string]string{
				"reason":     reason,
				"bootSource": source,
			}, cmd.OutOrStdout())
		},
	}
	bootSource.Flags().String("reason", "", "boot source change reason")
	bootSource.Flags().String("boot-source", "pxe", "boot source")
	release := &cobra.Command{
		Use:   "release <machine-id>",
		Short: "Release a machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/release", map[string]string{
				"reason": reason,
			}, cmd.OutOrStdout())
		},
	}
	release.Flags().String("reason", "", "release reason")

	reboot := &cobra.Command{
		Use:   "reboot <machine-id>",
		Short: "Run the day-2 reboot action",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			approvalID, _ := cmd.Flags().GetString("approval-id")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/action-executions", map[string]string{
				"machineId":  args[0],
				"action":     "reboot",
				"reason":     reason,
				"approvalId": approvalID,
			}, cmd.OutOrStdout())
		},
	}
	reboot.Flags().String("reason", "", "reboot reason")
	reboot.Flags().String("approval-id", "", "approval id")

	reprovision := &cobra.Command{
		Use:   "reprovision <machine-id>",
		Short: "Run the day-2 reprovision action",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			approvalID, _ := cmd.Flags().GetString("approval-id")
			imageRef, _ := cmd.Flags().GetString("image-ref")
			profileRef, _ := cmd.Flags().GetString("profile-ref")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/action-executions", map[string]string{
				"machineId":  args[0],
				"action":     "reprovision",
				"reason":     reason,
				"approvalId": approvalID,
				"imageRef":   imageRef,
				"profileRef": profileRef,
			}, cmd.OutOrStdout())
		},
	}
	reprovision.Flags().String("reason", "", "reprovision reason")
	reprovision.Flags().String("approval-id", "", "approval id")
	reprovision.Flags().String("image-ref", "", "image ref")
	reprovision.Flags().String("profile-ref", "", "profile ref")
	_ = reprovision.MarkFlagRequired("approval-id")
	_ = reprovision.MarkFlagRequired("image-ref")
	_ = reprovision.MarkFlagRequired("profile-ref")

	maintenanceEnter := &cobra.Command{
		Use:   "maintenance-enter <machine-id>",
		Short: "Enter maintenance mode",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/action-executions", map[string]string{
				"machineId": args[0],
				"action":    "maintenance-enter",
				"reason":    reason,
			}, cmd.OutOrStdout())
		},
	}
	maintenanceEnter.Flags().String("reason", "", "maintenance reason")

	maintenanceExit := &cobra.Command{
		Use:   "maintenance-exit <machine-id>",
		Short: "Exit maintenance mode",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/action-executions", map[string]string{
				"machineId": args[0],
				"action":    "maintenance-exit",
				"reason":    reason,
			}, cmd.OutOrStdout())
		},
	}
	maintenanceExit.Flags().String("reason", "", "maintenance exit reason")

	remoteTask := &cobra.Command{
		Use:   "remote-task <machine-id>",
		Short: "Run a bounded remote task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			approvalID, _ := cmd.Flags().GetString("approval-id")
			command, _ := cmd.Flags().GetString("command")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/action-executions", map[string]string{
				"machineId":  args[0],
				"action":     "remote-task",
				"reason":     reason,
				"approvalId": approvalID,
				"command":    command,
			}, cmd.OutOrStdout())
		},
	}
	remoteTask.Flags().String("reason", "", "remote task reason")
	remoteTask.Flags().String("approval-id", "", "approval id")
	remoteTask.Flags().String("command", "", "bounded command to run")
	_ = remoteTask.MarkFlagRequired("approval-id")
	_ = remoteTask.MarkFlagRequired("command")

	cmd.AddCommand(create, list, get, commission, provision, allocate, image, powerOn, powerOff, powerCycle, bootSource, release, reboot, reprovision, maintenanceEnter, maintenanceExit, remoteTask)
	return cmd
}

func newWorkflowsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "workflows"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List workflows",
		RunE: func(cmd *cobra.Command, _ []string) error {
			machineID, _ := cmd.Flags().GetString("machine-id")
			path := "/v1/workflows"
			if machineID != "" {
				path += "?machineId=" + machineID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("machine-id", "", "filter by machine id")

	get := &cobra.Command{
		Use:   "get <workflow-id>",
		Short: "Get one workflow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/workflows/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	events := &cobra.Command{
		Use:   "events <workflow-id>",
		Short: "List events for one workflow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/workflows/"+args[0]+"/events", nil, cmd.OutOrStdout())
		},
	}

	cmd.AddCommand(list, get, events)
	return cmd
}

func newDiscoveriesCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "discoveries"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List discoveries",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			path := "/v1/discoveries"
			if siteID != "" {
				path += "?siteId=" + siteID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("site-id", "", "filter by site id")
	get := &cobra.Command{
		Use:   "get <discovery-id>",
		Short: "Get one discovery",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/discoveries/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	accept := &cobra.Command{
		Use:   "accept <discovery-id>",
		Short: "Accept a discovery into machine inventory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/discoveries/"+args[0]+"/actions/accept", nil, cmd.OutOrStdout())
		},
	}

	cmd.AddCommand(list, get, accept)
	return cmd
}

func newArtifactsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "artifacts"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List artifact sources",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/artifacts", nil, cmd.OutOrStdout())
		},
	}
	get := &cobra.Command{
		Use:   "get <artifact-id>",
		Short: "Get one artifact source",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/artifacts/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create an artifact source",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ref, _ := cmd.Flags().GetString("ref")
			name, _ := cmd.Flags().GetString("name")
			backend, _ := cmd.Flags().GetString("backend")
			baseURL, _ := cmd.Flags().GetString("base-url")
			bucket, _ := cmd.Flags().GetString("bucket")
			prefix, _ := cmd.Flags().GetString("prefix")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/artifacts", map[string]string{
				"ref":     ref,
				"name":    name,
				"backend": backend,
				"baseUrl": baseURL,
				"bucket":  bucket,
				"prefix":  prefix,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("ref", "", "artifact ref")
	create.Flags().String("name", "", "artifact name")
	create.Flags().String("backend", "filesystem", "artifact backend")
	create.Flags().String("base-url", "", "artifact base URL")
	create.Flags().String("bucket", "", "artifact bucket for s3")
	create.Flags().String("prefix", "", "artifact prefix")
	_ = create.MarkFlagRequired("ref")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("base-url")
	cmd.AddCommand(list, get, create)
	return cmd
}

func newImagesCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "images"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List provisioning images",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/images", nil, cmd.OutOrStdout())
		},
	}
	get := &cobra.Command{
		Use:   "get <image-id>",
		Short: "Get one image",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/images/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a provisioning image",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ref, _ := cmd.Flags().GetString("ref")
			name, _ := cmd.Flags().GetString("name")
			architecture, _ := cmd.Flags().GetString("architecture")
			artifactRef, _ := cmd.Flags().GetString("artifact-ref")
			kernelPath, _ := cmd.Flags().GetString("kernel-path")
			initrdPath, _ := cmd.Flags().GetString("initrd-path")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/images", map[string]string{
				"ref":          ref,
				"name":         name,
				"architecture": architecture,
				"artifactRef":  artifactRef,
				"kernelPath":   kernelPath,
				"initrdPath":   initrdPath,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("ref", "", "image ref")
	create.Flags().String("name", "", "image name")
	create.Flags().String("architecture", "", "image architecture")
	create.Flags().String("artifact-ref", "", "artifact ref")
	create.Flags().String("kernel-path", "vmlinuz", "kernel path")
	create.Flags().String("initrd-path", "initrd", "initrd path")
	_ = create.MarkFlagRequired("ref")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("architecture")
	_ = create.MarkFlagRequired("artifact-ref")
	cmd.AddCommand(list, get, create)
	return cmd
}

func newProfilesCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "profiles"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List provisioning profiles",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/profiles", nil, cmd.OutOrStdout())
		},
	}
	get := &cobra.Command{
		Use:   "get <profile-id>",
		Short: "Get one profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/profiles/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a provisioning profile",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ref, _ := cmd.Flags().GetString("ref")
			name, _ := cmd.Flags().GetString("name")
			cloudConfigTemplate, _ := cmd.Flags().GetString("cloud-config-template")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/profiles", map[string]string{
				"ref":                 ref,
				"name":                name,
				"cloudConfigTemplate": cloudConfigTemplate,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("ref", "", "profile ref")
	create.Flags().String("name", "", "profile name")
	create.Flags().String("cloud-config-template", "", "cloud-config template")
	_ = create.MarkFlagRequired("ref")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("cloud-config-template")
	cmd.AddCommand(list, get, create)
	return cmd
}

func newAuditCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "audit"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List audit events",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/audit-events", nil, cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(list)
	return cmd
}

func newDay2ActionsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "day2-actions"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List registered day-2 actions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/day2-actions", nil, cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(list)
	return cmd
}

func newActionExecutionsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "action-executions"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List action executions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			machineID, _ := cmd.Flags().GetString("machine-id")
			path := "/v1/action-executions"
			if machineID != "" {
				path += "?machineId=" + machineID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("machine-id", "", "filter by machine id")
	get := &cobra.Command{
		Use:   "get <execution-id>",
		Short: "Get one action execution",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/action-executions/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	evidence := &cobra.Command{
		Use:   "evidence <execution-id>",
		Short: "List evidence for one action execution",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/action-executions/"+args[0]+"/evidence", nil, cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(list, get, evidence)
	return cmd
}

func newApprovalsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "approvals"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List approvals",
		RunE: func(cmd *cobra.Command, _ []string) error {
			machineID, _ := cmd.Flags().GetString("machine-id")
			path := "/v1/approvals"
			if machineID != "" {
				path += "?machineId=" + machineID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("machine-id", "", "filter by machine id")
	create := &cobra.Command{
		Use:   "create",
		Short: "Create an approval for a day-2 action",
		RunE: func(cmd *cobra.Command, _ []string) error {
			machineID, _ := cmd.Flags().GetString("machine-id")
			action, _ := cmd.Flags().GetString("action")
			decision, _ := cmd.Flags().GetString("decision")
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/approvals", map[string]string{
				"machineId": machineID,
				"action":    action,
				"decision":  decision,
				"reason":    reason,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("machine-id", "", "machine id")
	create.Flags().String("action", "", "day-2 action name")
	create.Flags().String("decision", "approved", "approval decision")
	create.Flags().String("reason", "", "approval reason")
	_ = create.MarkFlagRequired("machine-id")
	_ = create.MarkFlagRequired("action")
	cmd.AddCommand(list, create)
	return cmd
}

func newPolicyDecisionsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "policy-decisions"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List policy decisions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			machineID, _ := cmd.Flags().GetString("machine-id")
			path := "/v1/policy-decisions"
			if machineID != "" {
				path += "?machineId=" + machineID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("machine-id", "", "filter by machine id")
	cmd.AddCommand(list)
	return cmd
}

func newSyncJobsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "sync-jobs"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List artifact sync jobs",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			path := "/v1/sync-jobs"
			if siteID != "" {
				path += "?siteId=" + siteID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("site-id", "", "filter by site id")
	get := &cobra.Command{
		Use:   "get <job-id>",
		Short: "Get one sync job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/sync-jobs/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create an artifact sync job",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			artifactRef, _ := cmd.Flags().GetString("artifact-ref")
			mode, _ := cmd.Flags().GetString("mode")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/sync-jobs", map[string]string{
				"siteId":      siteID,
				"artifactRef": artifactRef,
				"mode":        mode,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("site-id", "", "site id")
	create.Flags().String("artifact-ref", "", "artifact ref")
	create.Flags().String("mode", "preseed", "sync mode")
	_ = create.MarkFlagRequired("site-id")
	_ = create.MarkFlagRequired("artifact-ref")
	cmd.AddCommand(list, get, create)
	return cmd
}

func newIntegrationJobsCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "integration-jobs"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List integration jobs",
		RunE: func(cmd *cobra.Command, _ []string) error {
			siteID, _ := cmd.Flags().GetString("site-id")
			path := "/v1/integration-jobs"
			if siteID != "" {
				path += "?siteId=" + siteID
			}
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, cmd.OutOrStdout())
		},
	}
	list.Flags().String("site-id", "", "filter by site id")
	get := &cobra.Command{
		Use:   "get <job-id>",
		Short: "Get one integration job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/integration-jobs/"+args[0], nil, cmd.OutOrStdout())
		},
	}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create an integration job",
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			siteID, _ := cmd.Flags().GetString("site-id")
			machineID, _ := cmd.Flags().GetString("machine-id")
			kind, _ := cmd.Flags().GetString("kind")
			provider, _ := cmd.Flags().GetString("provider")
			endpoint, _ := cmd.Flags().GetString("endpoint")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/integration-jobs", map[string]string{
				"name":      name,
				"siteId":    siteID,
				"machineId": machineID,
				"kind":      kind,
				"provider":  provider,
				"endpoint":  endpoint,
			}, cmd.OutOrStdout())
		},
	}
	create.Flags().String("name", "", "integration job name")
	create.Flags().String("site-id", "", "site id")
	create.Flags().String("machine-id", "", "machine id filter")
	create.Flags().String("kind", "", "integration kind")
	create.Flags().String("provider", "", "integration provider")
	create.Flags().String("endpoint", "", "remote endpoint")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("site-id")
	_ = create.MarkFlagRequired("kind")
	_ = create.MarkFlagRequired("provider")
	_ = create.MarkFlagRequired("endpoint")
	run := &cobra.Command{
		Use:   "run <job-id>",
		Short: "Run an integration job now",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/integration-jobs/"+args[0]+"/actions/run", nil, cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(list, get, create, run)
	return cmd
}

func requestJSON(ctx context.Context, client *http.Client, cfg Config, method, path string, payload any, output io.Writer) error {
	if output == nil {
		output = os.Stdout
	}

	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("marshal payload: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, cfg.BaseURL+path, body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("api returned %s: %s", resp.Status, string(responseBody))
	}

	var formatted bytes.Buffer
	if err := json.Indent(&formatted, responseBody, "", "  "); err == nil {
		_, _ = formatted.WriteTo(output)
		_, _ = output.Write([]byte("\n"))
		return nil
	}
	_, _ = output.Write(responseBody)
	return nil
}

func labelsFromFlags(items []string) map[string]string {
	if len(items) == 0 {
		return nil
	}
	out := map[string]string{}
	for _, item := range items {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		out[key] = value
	}
	return out
}

func interfacesFromFlags(items []string) ([]machine.Interface, error) {
	if len(items) == 0 {
		return nil, nil
	}
	out := make([]machine.Interface, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item) == "" {
			continue
		}
		var iface machine.Interface
		for _, field := range strings.Split(item, ",") {
			key, value, ok := strings.Cut(field, "=")
			if !ok {
				return nil, fmt.Errorf("invalid interface field %q", field)
			}
			switch strings.TrimSpace(key) {
			case "id":
				iface.ID = strings.TrimSpace(value)
			case "name":
				iface.Name = strings.TrimSpace(value)
			case "macAddress":
				iface.MACAddress = strings.TrimSpace(value)
			case "ipAddress":
				iface.IPAddress = strings.TrimSpace(value)
			case "networkName":
				iface.NetworkName = strings.TrimSpace(value)
			case "pxeEnabled":
				enabled, err := strconv.ParseBool(strings.TrimSpace(value))
				if err != nil {
					return nil, fmt.Errorf("invalid pxeEnabled value %q", value)
				}
				iface.PXEEnabled = enabled
			default:
				return nil, fmt.Errorf("unsupported interface key %q", key)
			}
		}
		out = append(out, iface)
	}
	return out, nil
}
