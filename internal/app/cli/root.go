package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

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
		newAgentsCommand(cfg, client),
		newMachinesCommand(cfg, client),
		newWorkflowsCommand(cfg, client),
		newAuditCommand(cfg, client),
	)
	return root
}

func newSitesCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "sites"}
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a site",
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, _ := cmd.Flags().GetString("name")
			slug, _ := cmd.Flags().GetString("slug")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/sites", map[string]string{
				"name": name,
				"slug": slug,
			}, nil)
		},
	}
	create.Flags().String("name", "", "site display name")
	create.Flags().String("slug", "", "site slug")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("slug")
	cmd.AddCommand(create)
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
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, nil)
		},
	}
	list.Flags().String("site-id", "", "filter by site id")
	cmd.AddCommand(list)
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
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines", map[string]string{
				"siteId":       siteID,
				"hostname":     hostname,
				"architecture": architecture,
			}, nil)
		},
	}
	create.Flags().String("site-id", "", "site id")
	create.Flags().String("hostname", "", "machine hostname")
	create.Flags().String("architecture", "", "machine architecture")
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
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, nil)
		},
	}
	list.Flags().String("site-id", "", "filter by site id")

	get := &cobra.Command{
		Use:   "get <machine-id>",
		Short: "Get one machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/machines/"+args[0], nil, nil)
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
			}, nil)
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
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/provision", map[string]string{
				"reason":     reason,
				"imageRef":   imageRef,
				"profileRef": profileRef,
			}, nil)
		},
	}
	provision.Flags().String("reason", "", "provision reason")
	provision.Flags().String("image-ref", "ubuntu-24.04", "image ref")
	provision.Flags().String("profile-ref", "default", "profile ref")

	powerCycle := &cobra.Command{
		Use:   "power-cycle <machine-id>",
		Short: "Power cycle a machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			return requestJSON(cmd.Context(), client, cfg, http.MethodPost, "/v1/machines/"+args[0]+"/actions/power-cycle", map[string]string{
				"reason": reason,
			}, nil)
		},
	}
	powerCycle.Flags().String("reason", "", "power cycle reason")

	cmd.AddCommand(create, list, get, commission, provision, powerCycle)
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
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, path, nil, nil)
		},
	}
	list.Flags().String("machine-id", "", "filter by machine id")

	get := &cobra.Command{
		Use:   "get <workflow-id>",
		Short: "Get one workflow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/workflows/"+args[0], nil, nil)
		},
	}

	cmd.AddCommand(list, get)
	return cmd
}

func newAuditCommand(cfg Config, client *http.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "audit"}
	list := &cobra.Command{
		Use:   "list",
		Short: "List audit events",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return requestJSON(cmd.Context(), client, cfg, http.MethodGet, "/v1/audit-events", nil, nil)
		},
	}
	cmd.AddCommand(list)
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
