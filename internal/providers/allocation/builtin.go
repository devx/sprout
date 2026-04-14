package allocation

import (
	"context"
	"sort"
	"strconv"

	coreallocation "github.com/opencenter/openCenter-sprout/internal/core/allocation"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

type builtinStore interface {
	ListMachines(ctx context.Context, siteID string) ([]machine.Machine, error)
}

type Builtin struct {
	store builtinStore
}

func NewBuiltin(store builtinStore) *Builtin {
	return &Builtin{store: store}
}

func (b *Builtin) Allocate(ctx context.Context, req coreallocation.Request) ([]coreallocation.Match, error) {
	items, err := b.store.ListMachines(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	matches := make([]coreallocation.Match, 0, len(items))
	for _, item := range items {
		if item.LifecycleState != machine.StateReady {
			continue
		}
		if req.Architecture != "" && item.Architecture != req.Architecture {
			continue
		}
		if !matchesLabels(item.Labels, req.Labels) {
			continue
		}
		if req.MinMemoryMiB > 0 && memoryMiB(item.Labels) < req.MinMemoryMiB {
			continue
		}
		if req.MinDiskBytes > 0 && bootDiskBytes(item.Disks) < req.MinDiskBytes {
			continue
		}
		matches = append(matches, coreallocation.Match{
			MachineID: item.ID,
			Hostname:  item.Hostname,
			SiteID:    item.SiteID,
			Labels:    cloneLabels(item.Labels),
		})
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].Hostname < matches[j].Hostname })
	if req.Count > 0 && len(matches) > req.Count {
		matches = matches[:req.Count]
	}
	return matches, nil
}

func matchesLabels(have, want map[string]string) bool {
	for key, value := range want {
		if have[key] != value {
			return false
		}
	}
	return true
}

func memoryMiB(labels map[string]string) int {
	value, _ := strconv.Atoi(labels["memoryMiB"])
	return value
}

func bootDiskBytes(disks []machine.Disk) int64 {
	var largest int64
	for _, disk := range disks {
		if disk.BootCandidate && disk.SizeBytes > largest {
			largest = disk.SizeBytes
		}
	}
	return largest
}

func cloneLabels(input map[string]string) map[string]string {
	if len(input) == 0 {
		return nil
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}
