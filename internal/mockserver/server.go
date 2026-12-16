// Package mockserver is an in-memory implementation of the subset of the
// Linode API v4 used by CloudPilot (instances, domains, volumes, profile).
//
// It lets you try the SDK, CLI and Terraform provider without a cloud account,
// and is used as the backend for most of the project's tests.
package mockserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Options configure the mock server.
type Options struct {
	// Token, when non-empty, is the only accepted bearer token. When empty any
	// non-empty token is accepted.
	Token string
	// ProvisionDelay is how long new/booted instances report "provisioning"
	// before switching to "running".
	ProvisionDelay time.Duration
}

// Server is an http.Handler serving the mock API under the /v4 prefix.
type Server struct {
	opts Options
	mux  *http.ServeMux

	mu        sync.Mutex
	nextID    int
	instances map[int]*instance
	domains   map[int]*domain
	volumes   map[int]*volume
}

type instance struct {
	ID         int      `json:"id"`
	Label      string   `json:"label"`
	Region     string   `json:"region"`
	Type       string   `json:"type"`
	Image      string   `json:"image"`
	Status     string   `json:"status"`
	IPv4       []string `json:"ipv4"`
	IPv6       string   `json:"ipv6"`
	Tags       []string `json:"tags"`
	Hypervisor string   `json:"hypervisor"`
	Created    string   `json:"created"`
	Updated    string   `json:"updated"`
	Specs      specs    `json:"specs"`

	powered  bool
	bootedAt time.Time
}

type specs struct {
	Disk     int `json:"disk"`
	Memory   int `json:"memory"`
	VCPUs    int `json:"vcpus"`
	Transfer int `json:"transfer"`
	GPUs     int `json:"gpus"`
}

type domain struct {
	ID          int      `json:"id"`
	Domain      string   `json:"domain"`
	Type        string   `json:"type"`
	SOAEmail    string   `json:"soa_email"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Tags        []string `json:"tags"`
	TTLSec      int      `json:"ttl_sec"`
	RefreshSec  int      `json:"refresh_sec"`
	RetrySec    int      `json:"retry_sec"`
	ExpireSec   int      `json:"expire_sec"`
}

type volume struct {
	ID             int      `json:"id"`
	Label          string   `json:"label"`
	Size           int      `json:"size"`
	Region         string   `json:"region"`
	Status         string   `json:"status"`
	LinodeID       *int     `json:"linode_id"`
	FilesystemPath string   `json:"filesystem_path"`
	Tags           []string `json:"tags"`
}

var regions = map[string]bool{
	"us-east": true, "us-central": true, "us-west": true, "us-southeast": true,
	"us-ord": true, "us-iad": true, "eu-west": true, "eu-central": true,
	"ap-west": true, "ap-south": true, "ap-northeast": true, "ap-southeast": true,
	"in-maa": true, "in-bom-2": true, "de-fra-2": true,
}

var planSpecs = map[string]specs{
	"g6-nanode-1":   {Disk: 25600, Memory: 1024, VCPUs: 1, Transfer: 1000},
	"g6-standard-1": {Disk: 51200, Memory: 2048, VCPUs: 1, Transfer: 2000},
	"g6-standard-2": {Disk: 81920, Memory: 4096, VCPUs: 2, Transfer: 4000},
	"g6-standard-4": {Disk: 163840, Memory: 8192, VCPUs: 4, Transfer: 5000},
}

// New creates a mock server.
func New(opts Options) *Server {
	s := &Server{
		opts:      opts,
		mux:       http.NewServeMux(),
		nextID:    100000,
		instances: map[int]*instance{},
		domains:   map[int]*domain{},
		volumes:   map[int]*volume{},
	}
	s.routes()
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		writeErrors(w, http.StatusUnauthorized, fe("", "Invalid Token"))
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) authorized(r *http.Request) bool {
	h := r.Header.Get("Authorization")
	tok := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	if !strings.HasPrefix(h, "Bearer ") || tok == "" {
		return false
	}
	return s.opts.Token == "" || tok == s.opts.Token
}

func (s *Server) routes() {
	m := s.mux
	m.HandleFunc("GET /v4/profile", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"uid": 1234, "username": "demo-user", "email": "demo@example.com"})
	})

	m.HandleFunc("GET /v4/linode/instances", s.listInstances)
	m.HandleFunc("POST /v4/linode/instances", s.createInstance)
	m.HandleFunc("GET /v4/linode/instances/{id}", s.getInstance)
	m.HandleFunc("PUT /v4/linode/instances/{id}", s.updateInstance)
	m.HandleFunc("DELETE /v4/linode/instances/{id}", s.deleteInstance)
	m.HandleFunc("POST /v4/linode/instances/{id}/boot", s.power(true))
	m.HandleFunc("POST /v4/linode/instances/{id}/reboot", s.power(true))
	m.HandleFunc("POST /v4/linode/instances/{id}/shutdown", s.power(false))

	m.HandleFunc("GET /v4/domains", s.listDomains)
	m.HandleFunc("POST /v4/domains", s.createDomain)
	m.HandleFunc("GET /v4/domains/{id}", s.getDomain)
	m.HandleFunc("PUT /v4/domains/{id}", s.updateDomain)
	m.HandleFunc("DELETE /v4/domains/{id}", s.deleteDomain)

	m.HandleFunc("GET /v4/volumes", s.listVolumes)
	m.HandleFunc("POST /v4/volumes", s.createVolume)
	m.HandleFunc("GET /v4/volumes/{id}", s.getVolume)
	m.HandleFunc("PUT /v4/volumes/{id}", s.updateVolume)
	m.HandleFunc("DELETE /v4/volumes/{id}", s.deleteVolume)

	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeErrors(w, http.StatusNotFound, fe("", "Not found"))
	})
}

// ---- helpers ----

type fieldErr struct {
	Field  string `json:"field,omitempty"`
	Reason string `json:"reason"`
}

func fe(field, reason string) fieldErr { return fieldErr{Field: field, Reason: reason} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErrors(w http.ResponseWriter, status int, errs ...fieldErr) {
	writeJSON(w, status, map[string]any{"errors": errs})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErrors(w, http.StatusBadRequest, fe("", "Request body is not valid JSON"))
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeErrors(w, http.StatusNotFound, fe("", "Not found"))
		return 0, false
	}
	return id, true
}

func notFound(w http.ResponseWriter) { writeErrors(w, http.StatusNotFound, fe("", "Not found")) }

// paginate writes one page of items using the API's page/page_size query.
func paginate[T any](w http.ResponseWriter, r *http.Request, items []T) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 100
	}
	if size > 500 {
		size = 500
	}
	total := len(items)
	pages := (total + size - 1) / size
	if pages == 0 {
		pages = 1
	}
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	data := items[start:end]
	if data == nil {
		data = []T{}
	}
	writeJSON(w, 200, map[string]any{"data": data, "page": page, "pages": pages, "results": total})
}

func (s *Server) newID() int {
	s.nextID++
	return s.nextID
}

func now() string { return time.Now().UTC().Format("2006-01-02T15:04:05") }

func orEmpty(t []string) []string {
	if t == nil {
		return []string{}
	}
	return t
}

// ---- instances ----

func (s *Server) view(i *instance) instance {
	v := *i
	switch {
	case !i.powered:
		v.Status = "offline"
	case time.Since(i.bootedAt) < s.opts.ProvisionDelay:
		v.Status = "provisioning"
	default:
		v.Status = "running"
	}
	return v
}

func (s *Server) listInstances(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	items := make([]instance, 0, len(s.instances))
	for _, i := range s.instances {
		items = append(items, s.view(i))
	}
	s.mu.Unlock()
	sort.Slice(items, func(a, b int) bool { return items[a].ID < items[b].ID })
	paginate(w, r, items)
}

func (s *Server) createInstance(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Region         string   `json:"region"`
		Type           string   `json:"type"`
		Label          string   `json:"label"`
		Image          string   `json:"image"`
		RootPass       string   `json:"root_pass"`
		AuthorizedKeys []string `json:"authorized_keys"`
		Tags           []string `json:"tags"`
		Booted         *bool    `json:"booted"`
	}
	if !decode(w, r, &in) {
		return
	}
	var errs []fieldErr
	if in.Region == "" {
		errs = append(errs, fe("region", "region is required"))
	} else if !regions[in.Region] {
		errs = append(errs, fe("region", "region is not valid"))
	}
	if in.Type == "" {
		errs = append(errs, fe("type", "type is required"))
	}
	if in.Image != "" && in.RootPass == "" {
		errs = append(errs, fe("root_pass", "root_pass is required when specifying an image"))
	}
	if in.RootPass != "" && len(in.RootPass) < 8 {
		errs = append(errs, fe("root_pass", "Password must be at least 8 characters"))
	}
	if len(errs) > 0 {
		writeErrors(w, http.StatusBadRequest, errs...)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.instances {
		if in.Label != "" && existing.Label == in.Label {
			writeErrors(w, http.StatusBadRequest, fe("label", "Label must be unique among your Linodes"))
			return
		}
	}
	id := s.newID()
	label := in.Label
	if label == "" {
		label = fmt.Sprintf("linode%d", id)
	}
	sp, ok := planSpecs[in.Type]
	if !ok {
		sp = specs{Disk: 25600, Memory: 1024, VCPUs: 1, Transfer: 1000}
	}
	booted := in.Booted == nil || *in.Booted
	inst := &instance{
		ID: id, Label: label, Region: in.Region, Type: in.Type, Image: in.Image,
		IPv4:       []string{fmt.Sprintf("172.105.%d.%d", (id/250)%250, id%250+1)},
		IPv6:       fmt.Sprintf("2600:3c03::f03c:93ff:fe%02x:%04x/128", (id>>16)&0xff, id&0xffff),
		Tags:       orEmpty(in.Tags),
		Hypervisor: "kvm", Created: now(), Updated: now(), Specs: sp,
		powered: booted, bootedAt: time.Now(),
	}
	s.instances[id] = inst
	writeJSON(w, 200, s.view(inst))
}

func (s *Server) getInstance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	inst, found := s.instances[id]
	if !found {
		notFound(w)
		return
	}
	writeJSON(w, 200, s.view(inst))
}

func (s *Server) updateInstance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Label *string   `json:"label"`
		Tags  *[]string `json:"tags"`
	}
	if !decode(w, r, &in) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	inst, found := s.instances[id]
	if !found {
		notFound(w)
		return
	}
	if in.Label != nil && *in.Label != "" {
		for _, other := range s.instances {
			if other.ID != id && other.Label == *in.Label {
				writeErrors(w, http.StatusBadRequest, fe("label", "Label must be unique among your Linodes"))
				return
			}
		}
		inst.Label = *in.Label
	}
	if in.Tags != nil {
		inst.Tags = orEmpty(*in.Tags)
	}
	inst.Updated = now()
	writeJSON(w, 200, s.view(inst))
}

func (s *Server) deleteInstance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.instances[id]; !found {
		notFound(w)
		return
	}
	delete(s.instances, id)
	writeJSON(w, 200, map[string]any{})
}

func (s *Server) power(on bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		inst, found := s.instances[id]
		if !found {
			notFound(w)
			return
		}
		inst.powered = on
		if on {
			inst.bootedAt = time.Now()
		}
		writeJSON(w, 200, map[string]any{})
	}
}

// ---- domains ----

func (s *Server) listDomains(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	items := make([]domain, 0, len(s.domains))
	for _, d := range s.domains {
		items = append(items, *d)
	}
	s.mu.Unlock()
	sort.Slice(items, func(a, b int) bool { return items[a].ID < items[b].ID })
	paginate(w, r, items)
}

func (s *Server) createDomain(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Domain      string   `json:"domain"`
		Type        string   `json:"type"`
		SOAEmail    string   `json:"soa_email"`
		Description string   `json:"description"`
		Tags        []string `json:"tags"`
		TTLSec      int      `json:"ttl_sec"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Type == "" {
		in.Type = "master"
	}
	var errs []fieldErr
	if in.Domain == "" {
		errs = append(errs, fe("domain", "domain is required"))
	}
	if in.Type != "master" && in.Type != "slave" {
		errs = append(errs, fe("type", "type must be master or slave"))
	}
	if in.Type == "master" && in.SOAEmail == "" {
		errs = append(errs, fe("soa_email", "soa_email is required when type=master"))
	}
	if len(errs) > 0 {
		writeErrors(w, http.StatusBadRequest, errs...)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.domains {
		if d.Domain == in.Domain {
			writeErrors(w, http.StatusBadRequest, fe("domain", "A domain with that name already exists"))
			return
		}
	}
	d := &domain{
		ID: s.newID(), Domain: in.Domain, Type: in.Type, SOAEmail: in.SOAEmail,
		Description: in.Description, Status: "active", Tags: orEmpty(in.Tags),
		TTLSec: in.TTLSec, RefreshSec: 0, RetrySec: 0, ExpireSec: 0,
	}
	s.domains[d.ID] = d
	writeJSON(w, 200, d)
}

func (s *Server) getDomain(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, found := s.domains[id]
	if !found {
		notFound(w)
		return
	}
	writeJSON(w, 200, d)
}

func (s *Server) updateDomain(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		SOAEmail    *string   `json:"soa_email"`
		Description *string   `json:"description"`
		Tags        *[]string `json:"tags"`
		TTLSec      *int      `json:"ttl_sec"`
	}
	if !decode(w, r, &in) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, found := s.domains[id]
	if !found {
		notFound(w)
		return
	}
	if in.SOAEmail != nil && *in.SOAEmail != "" {
		d.SOAEmail = *in.SOAEmail
	}
	if in.Description != nil {
		d.Description = *in.Description
	}
	if in.Tags != nil {
		d.Tags = orEmpty(*in.Tags)
	}
	if in.TTLSec != nil {
		d.TTLSec = *in.TTLSec
	}
	writeJSON(w, 200, d)
}

func (s *Server) deleteDomain(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.domains[id]; !found {
		notFound(w)
		return
	}
	delete(s.domains, id)
	writeJSON(w, 200, map[string]any{})
}

// ---- volumes ----

func (s *Server) listVolumes(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	items := make([]volume, 0, len(s.volumes))
	for _, v := range s.volumes {
		items = append(items, *v)
	}
	s.mu.Unlock()
	sort.Slice(items, func(a, b int) bool { return items[a].ID < items[b].ID })
	paginate(w, r, items)
}

func (s *Server) createVolume(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Label    string   `json:"label"`
		Region   string   `json:"region"`
		Size     int      `json:"size"`
		LinodeID *int     `json:"linode_id"`
		Tags     []string `json:"tags"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Size == 0 {
		in.Size = 20
	}
	var errs []fieldErr
	if in.Label == "" {
		errs = append(errs, fe("label", "label is required"))
	}
	if in.Size < 10 || in.Size > 10240 {
		errs = append(errs, fe("size", "size must be between 10 and 10240"))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if in.LinodeID != nil {
		inst, ok := s.instances[*in.LinodeID]
		if !ok {
			errs = append(errs, fe("linode_id", "Linode not found"))
		} else if in.Region == "" {
			in.Region = inst.Region
		}
	}
	if in.Region == "" || !regions[in.Region] {
		errs = append(errs, fe("region", "a valid region is required"))
	}
	if len(errs) > 0 {
		writeErrors(w, http.StatusBadRequest, errs...)
		return
	}
	id := s.newID()
	v := &volume{
		ID: id, Label: in.Label, Size: in.Size, Region: in.Region, Status: "active",
		LinodeID: in.LinodeID, Tags: orEmpty(in.Tags),
		FilesystemPath: "/dev/disk/by-id/scsi-0Linode_Volume_" + in.Label,
	}
	s.volumes[id] = v
	writeJSON(w, 200, v)
}

func (s *Server) getVolume(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, found := s.volumes[id]
	if !found {
		notFound(w)
		return
	}
	writeJSON(w, 200, v)
}

func (s *Server) updateVolume(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Label *string   `json:"label"`
		Tags  *[]string `json:"tags"`
	}
	if !decode(w, r, &in) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, found := s.volumes[id]
	if !found {
		notFound(w)
		return
	}
	if in.Label != nil && *in.Label != "" {
		v.Label = *in.Label
	}
	if in.Tags != nil {
		v.Tags = orEmpty(*in.Tags)
	}
	writeJSON(w, 200, v)
}

func (s *Server) deleteVolume(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.volumes[id]; !found {
		notFound(w)
		return
	}
	delete(s.volumes, id)
	writeJSON(w, 200, map[string]any{})
}
