package setting

import (
	"fmt"
	"strconv"
	"sync"

	"app/comm"
	"app/service/store"
)

const (
	KeyCPUs          = "container.cpus"
	KeyMemoryMB      = "container.memory_mb"
	KeyPidsLimit     = "container.pids_limit"
	KeyMaxTotal      = "container.max_total"
	KeyMaxBasic      = "container.max_basic"
	KeyMaxAdvanced   = "container.max_advanced"
	KeyImageBasic    = "container.image_basic"
	KeyImageAdvanced = "container.image_advanced"
	KeyNetwork       = "container.network"
	KeyAPIURL        = "container.api_url"
	KeyHostGateway   = "container.host_gateway"
)

type Values struct {
	CPUs          float64 `json:"cpus"`
	MemoryMB      int     `json:"memory_mb"`
	PidsLimit     int     `json:"pids_limit"`
	MaxTotal      int     `json:"max_total"`
	MaxBasic      int     `json:"max_basic"`
	MaxAdvanced   int     `json:"max_advanced"`
	ImageBasic    string  `json:"image_basic"`
	ImageAdvanced string  `json:"image_advanced"`
	Network       string  `json:"network"`
	APIURL        string  `json:"api_url"`
	HostGateway   string  `json:"host_gateway"`
}

type Manager struct {
	mu  sync.RWMutex
	val Values
	st  *store.Store
}

func New(st *store.Store, c *comm.BizConfig) (*Manager, error) {
	v := Values{
		CPUs:          c.Container.CPUs,
		MemoryMB:      c.Container.MemoryMB,
		PidsLimit:     c.Container.PidsLimit,
		MaxTotal:      c.Container.MaxTotal,
		MaxBasic:      c.Container.MaxBasic,
		MaxAdvanced:   c.Container.MaxAdvanced,
		ImageBasic:    c.Container.ImageBasic,
		ImageAdvanced: c.Container.ImageAdvanced,
		Network:       c.Container.Network,
		APIURL:        c.Container.APIURL,
		HostGateway:   c.Container.HostGateway,
	}
	if v.CPUs <= 0 {
		v.CPUs = 1
	}
	if v.MemoryMB <= 0 {
		v.MemoryMB = 512
	}
	if v.PidsLimit <= 0 {
		v.PidsLimit = 256
	}
	if v.MaxTotal <= 0 {
		v.MaxTotal = 60
	}
	if v.MaxBasic <= 0 {
		v.MaxBasic = 50
	}
	if v.MaxAdvanced <= 0 {
		v.MaxAdvanced = 30
	}
	if v.Network == "" {
		v.Network = "exam-net"
	}
	m := &Manager{val: v, st: st}
	if err := m.load(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) load() error {
	kv, err := m.st.AllSettings()
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.applyMapLocked(kv)
	return nil
}

func (m *Manager) applyMapLocked(kv map[string]string) {
	if s, ok := kv[KeyCPUs]; ok {
		if f, err := strconv.ParseFloat(s, 64); err == nil && f > 0 {
			m.val.CPUs = f
		}
	}
	if s, ok := kv[KeyMemoryMB]; ok {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			m.val.MemoryMB = n
		}
	}
	if s, ok := kv[KeyPidsLimit]; ok {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			m.val.PidsLimit = n
		}
	}
	if s, ok := kv[KeyMaxTotal]; ok {
		if n, err := strconv.Atoi(s); err == nil && n >= 0 {
			m.val.MaxTotal = n
		}
	}
	if s, ok := kv[KeyMaxBasic]; ok {
		if n, err := strconv.Atoi(s); err == nil && n >= 0 {
			m.val.MaxBasic = n
		}
	}
	if s, ok := kv[KeyMaxAdvanced]; ok {
		if n, err := strconv.Atoi(s); err == nil && n >= 0 {
			m.val.MaxAdvanced = n
		}
	}
	if s, ok := kv[KeyImageBasic]; ok && s != "" {
		m.val.ImageBasic = s
	}
	if s, ok := kv[KeyImageAdvanced]; ok && s != "" {
		m.val.ImageAdvanced = s
	}
	if s, ok := kv[KeyNetwork]; ok && s != "" {
		m.val.Network = s
	}
	if s, ok := kv[KeyAPIURL]; ok && s != "" {
		m.val.APIURL = s
	}
	if s, ok := kv[KeyHostGateway]; ok {
		m.val.HostGateway = s
	}
}

func (m *Manager) Snapshot() Values {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.val
}

func (m *Manager) Update(kv map[string]string) (Values, error) {
	if err := m.st.SetSettings(kv); err != nil {
		return Values{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.applyMapLocked(kv)
	return m.val, nil
}

func (m *Manager) ToMap(v Values) map[string]string {
	return map[string]string{
		KeyCPUs:          fmt.Sprintf("%.2f", v.CPUs),
		KeyMemoryMB:      strconv.Itoa(v.MemoryMB),
		KeyPidsLimit:     strconv.Itoa(v.PidsLimit),
		KeyMaxTotal:      strconv.Itoa(v.MaxTotal),
		KeyMaxBasic:      strconv.Itoa(v.MaxBasic),
		KeyMaxAdvanced:   strconv.Itoa(v.MaxAdvanced),
		KeyImageBasic:    v.ImageBasic,
		KeyImageAdvanced: v.ImageAdvanced,
		KeyNetwork:       v.Network,
		KeyAPIURL:        v.APIURL,
		KeyHostGateway:   v.HostGateway,
	}
}
