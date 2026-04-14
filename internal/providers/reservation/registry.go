package reservation

import "sync"

type Reservation struct {
	SiteID     string
	MachineID  string
	NetworkID  string
	Zone       string
	Hostname   string
	Address    string
	MACAddress string
}

type Registry struct {
	mu    sync.RWMutex
	items map[string]Reservation
}

func NewRegistry() *Registry {
	return &Registry{items: map[string]Reservation{}}
}

func (r *Registry) Upsert(item Reservation) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[key(item.SiteID, item.MachineID)] = item
}

func (r *Registry) Delete(siteID, machineID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, key(siteID, machineID))
}

func (r *Registry) DeleteByName(zone, hostname string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for itemKey, item := range r.items {
		if item.Zone == zone && item.Hostname == hostname {
			delete(r.items, itemKey)
		}
	}
}

func (r *Registry) Get(siteID, machineID string) (Reservation, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[key(siteID, machineID)]
	return item, ok
}

func (r *Registry) FindByName(zone, hostname string) (Reservation, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.items {
		if item.Zone == zone && item.Hostname == hostname {
			return item, true
		}
	}
	return Reservation{}, false
}

func (r *Registry) FindByAddress(address string) (Reservation, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.items {
		if item.Address == address {
			return item, true
		}
	}
	return Reservation{}, false
}

func (r *Registry) List() []Reservation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Reservation, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, item)
	}
	return out
}

func key(siteID, machineID string) string {
	return siteID + "/" + machineID
}
