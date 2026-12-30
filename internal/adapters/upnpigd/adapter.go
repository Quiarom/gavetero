// Package upnpigd implements a universal, strictly read-only
// UPnP Internet Gateway Device (IGD) adapter (ADR 0007).
//
// It lets Gavetero read real device identity, WAN status, uptime,
// and active UPnP port-forwarding mappings on most modern and
// legacy home routers (TP-Link Archer/Deco, ASUS, Netgear, ISP
// gateways) without flashing firmware or requiring a vendor-
// specific HTML parser.
//
// Safety:
//   - Only loopback / RFC1918 targets are allowed.
//   - SOAP calls are gated by a strict read-only allowlist
//     (`GetStatusInfo`, `GetGenericPortMappingEntry`). Any
//     mutating action returns domain.ErrWriteForbidden.
//   - Capabilities that UPnP IGD cannot observe (WPS, Wi-Fi,
//     DMZ, Remote Management, DHCP leases) honestly return
//     domain.ErrUnverifiedEndpoint — never guessed as safe.
package upnpigd

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Quiarom/gavetero/internal/domain"
)

const (
	maxBodyBytes       = 2 << 20 // 2 MiB safety cap
	maxPortMappingScan = 64      // bounded read scan
)

// allowedReadOnlyActions pins the ONLY UPnP SOAP actions this
// adapter is permitted to invoke. Mutating actions like
// AddPortMapping or DeletePortMapping are rejected.
var allowedReadOnlyActions = map[string]bool{
	"GetStatusInfo":              true,
	"GetGenericPortMappingEntry": true,
}

var wanServiceTypes = []string{
	"urn:schemas-upnp-org:service:WANIPConnection:2",
	"urn:schemas-upnp-org:service:WANIPConnection:1",
	"urn:schemas-upnp-org:service:WANPPPConnection:1",
}

// Common HTTP description endpoints used by TP-Link Archer/Deco,
// ASUS, Netgear, D-Link, OpenWrt miniupnpd, and ISP routers.
var commonDescriptionPaths = []struct {
	port int
	path string
}{
	{1900, "/igd.xml"},
	{49152, "/gatedesc.xml"},
	{49152, "/igd.xml"},
	{5000, "/rootDesc.xml"},
	{52869, "/gatedesc.xml"},
	{5431, "/dyndev/uuid:0000e098"},
	{49000, "/igddesc.xml"},
}

// Adapter observes a home router via read-only UPnP IGD.
type Adapter struct {
	host       string
	descURL    string
	httpClient *http.Client

	mu          sync.Mutex
	parsed      bool
	device      igdDeviceInfo
	controlURL  string
	serviceType string
}

type igdDeviceInfo struct {
	Manufacturer string
	ModelName    string
	ModelNumber  string
	FriendlyName string
}

// NewFromDescriptionURL constructs an Adapter pointing at a known
// UPnP IGD root description XML URL on host (RFC1918 or loopback).
func NewFromDescriptionURL(host, descURL string, timeout time.Duration) (*Adapter, error) {
	if timeout <= 0 {
		timeout = 4 * time.Second
	}
	if err := validateLocalURL(descURL); err != nil {
		return nil, err
	}
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return errors.New("redirects are forbidden for UPnP IGD")
		},
	}
	return &Adapter{
		host:       host,
		descURL:    descURL,
		httpClient: client,
	}, nil
}

// Discover probes common UPnP IGD root description URLs on host
// (strictly RFC1918 / loopback) and returns the first valid IGD
// description URL found.
func Discover(ctx context.Context, host string) (string, bool) {
	cleanHost := strings.Trim(strings.TrimSpace(host), "[]")
	if h, _, err := net.SplitHostPort(cleanHost); err == nil {
		cleanHost = h
	}
	if !isLocalHost(cleanHost) {
		return "", false
	}

	client := &http.Client{
		Timeout: 1200 * time.Millisecond,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	for _, candidate := range commonDescriptionPaths {
		select {
		case <-ctx.Done():
			return "", false
		default:
		}
		target := fmt.Sprintf("http://%s:%d%s", cleanHost, candidate.port, candidate.path)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		resp.Body.Close()
		if readErr != nil || resp.StatusCode/100 != 2 {
			continue
		}
		if _, _, _, err := parseRootDescription(target, body); err == nil {
			return target, true
		}
	}
	return "", false
}

func (a *Adapter) ensureDescription(ctx context.Context) error {
	a.mu.Lock()
	if a.parsed {
		a.mu.Unlock()
		return nil
	}
	a.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.descURL, nil)
	if err != nil {
		return err
	}
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrUnreachable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%w: UPnP description HTTP %d", domain.ErrUnexpectedResponse, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return err
	}
	dev, ctrlURL, svcType, err := parseRootDescription(a.descURL, body)
	if err != nil {
		return err
	}
	if err := validateLocalURL(ctrlURL); err != nil {
		return err
	}

	a.mu.Lock()
	a.device = dev
	a.controlURL = ctrlURL
	a.serviceType = svcType
	a.parsed = true
	a.mu.Unlock()
	return nil
}

// Identify returns normalized device identity from the UPnP IGD root XML.
func (a *Adapter) Identify(ctx context.Context) (domain.DeviceInfo, error) {
	if err := a.ensureDescription(ctx); err != nil {
		return domain.DeviceInfo{}, err
	}
	a.mu.Lock()
	dev := a.device
	a.mu.Unlock()

	vendor := strings.TrimSpace(dev.Manufacturer)
	if vendor == "" {
		vendor = "UPnP IGD Router"
	}
	model := strings.TrimSpace(dev.ModelName)
	if model == "" {
		model = strings.TrimSpace(dev.FriendlyName)
	}
	if model == "" {
		model = "unknown"
	}
	hw := strings.TrimSpace(dev.ModelNumber)
	if hw == "" {
		hw = model
	}

	return domain.DeviceInfo{
		Vendor:            vendor,
		Model:             model,
		HardwareVersion:   domain.NewUntrusted(hw, "router:upnp-igd"),
		FirmwareVersion:   domain.NewUntrusted(strings.TrimSpace(dev.FriendlyName), "router:upnp-igd"),
		ManagementAddress: a.host,
		Authenticated:     domain.Unknown, // UPnP IGD is unauthenticated LAN discovery
		Provenance:        domain.ProvenanceObserved,
	}, nil
}

// Status queries read-only SOAP GetStatusInfo to report WAN status and uptime.
func (a *Adapter) Status(ctx context.Context) (domain.RouterStatus, error) {
	if err := a.ensureDescription(ctx); err != nil {
		return domain.RouterStatus{}, err
	}
	body, err := a.callReadOnlySOAP(ctx, "GetStatusInfo", "")
	if err != nil {
		return domain.RouterStatus{}, err
	}
	connStatus, uptimeSecs, err := parseStatusInfo(body)
	if err != nil {
		return domain.RouterStatus{}, err
	}
	return domain.RouterStatus{
		Reachable:  domain.True,
		WANStatus:  mapWANStatus(connStatus),
		Uptime:     time.Duration(uptimeSecs) * time.Second,
		UptimeSecs: domain.SomeInt(uptimeSecs),
		Provenance: domain.ProvenanceObserved,
	}, nil
}

// Clients honestly reports unsupported_or_unverified because UPnP IGD
// does not expose DHCP client lease tables.
func (a *Adapter) Clients(_ context.Context) ([]domain.Client, error) {
	return nil, domain.ErrUnverifiedEndpoint
}

// Security reads UPnP availability and counts active IGD port mappings
// via GetGenericPortMappingEntry. Capabilities outside UPnP IGD are
// explicitly marked unsupported.
func (a *Adapter) Security(ctx context.Context) (domain.SecurityState, error) {
	if err := a.ensureDescription(ctx); err != nil {
		return domain.SecurityState{}, err
	}
	count := a.countPortMappings(ctx)
	s := domain.SecurityState{
		WPSEnabled:              domain.Unknown,
		DMZEnabled:              domain.Unknown,
		UPnPEnabled:             domain.True,
		ActiveUPnPMappings:      domain.SomeInt(count),
		RemoteManagementEnabled: domain.Unknown,
		ForwardingRules:         domain.SomeInt(count),
		Provenance:              domain.ProvenanceObserved,
	}
	s.MarkUnsupported("wps", "UPnP IGD does not expose WPS state")
	s.MarkUnsupported("dmz", "UPnP IGD does not expose DMZ configuration")
	s.MarkUnsupported("remote_management", "UPnP IGD does not expose remote management state")
	return s, nil
}

// SecurityCapability serves individual /v0/security/<name> routes cleanly.
func (a *Adapter) SecurityCapability(ctx context.Context, name string) (domain.SecurityState, error) {
	switch name {
	case "upnp", "forwarding":
		return a.Security(ctx)
	default:
		return domain.SecurityState{}, domain.ErrUnverifiedEndpoint
	}
}

func (a *Adapter) countPortMappings(ctx context.Context) int {
	count := 0
	for i := 0; i < maxPortMappingScan; i++ {
		args := fmt.Sprintf("<NewPortMappingIndex>%d</NewPortMappingIndex>", i)
		_, err := a.callReadOnlySOAP(ctx, "GetGenericPortMappingEntry", args)
		if err != nil {
			// UPnP returns SOAP Fault 713 (SpecifiedArrayIndexInvalid) at end of table.
			break
		}
		count++
	}
	return count
}

// callReadOnlySOAP executes a strictly allowlisted read-only UPnP SOAP action.
func (a *Adapter) callReadOnlySOAP(ctx context.Context, action, innerArgs string) ([]byte, error) {
	if !allowedReadOnlyActions[action] {
		return nil, fmt.Errorf("%w: UPnP SOAP action %q is not in read-only allowlist", domain.ErrWriteForbidden, action)
	}
	a.mu.Lock()
	ctrlURL := a.controlURL
	svcType := a.serviceType
	a.mu.Unlock()

	if ctrlURL == "" || svcType == "" {
		return nil, domain.ErrUnexpectedResponse
	}
	if err := validateLocalURL(ctrlURL); err != nil {
		return nil, err
	}

	envelope := fmt.Sprintf(
		`<?xml version="1.0" encoding="utf-8"?>`+
			`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">`+
			`<s:Body><u:%s xmlns:u="%s">%s</u:%s></s:Body></s:Envelope>`,
		action, svcType, innerArgs, action,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ctrlURL, bytes.NewBufferString(envelope))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPACTION", fmt.Sprintf(`"%s#%s"`, svcType, action))

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrUnreachable, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%w: SOAP %s returned HTTP %d", domain.ErrUnexpectedResponse, action, resp.StatusCode)
	}
	return body, nil
}

// --- XML parsing helpers ---

type xmlRoot struct {
	Device xmlDevice `xml:"device"`
}

type xmlDevice struct {
	Manufacturer string       `xml:"manufacturer"`
	ModelName    string       `xml:"modelName"`
	ModelNumber  string       `xml:"modelNumber"`
	FriendlyName string       `xml:"friendlyName"`
	Services     []xmlService `xml:"serviceList>service"`
	Devices      []xmlDevice  `xml:"deviceList>device"`
}

type xmlService struct {
	ServiceType string `xml:"serviceType"`
	ControlURL  string `xml:"controlURL"`
}

func parseRootDescription(baseURL string, raw []byte) (igdDeviceInfo, string, string, error) {
	var root xmlRoot
	if err := xml.Unmarshal(raw, &root); err != nil {
		return igdDeviceInfo{}, "", "", fmt.Errorf("%w: invalid UPnP XML: %v", domain.ErrUnexpectedResponse, err)
	}
	svcType, ctrlPath := findWANService(root.Device)
	if svcType == "" || ctrlPath == "" {
		return igdDeviceInfo{}, "", "", fmt.Errorf("%w: no WANIPConnection/WANPPPConnection service in UPnP description", domain.ErrUnexpectedResponse)
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return igdDeviceInfo{}, "", "", err
	}
	rel, err := url.Parse(strings.TrimSpace(ctrlPath))
	if err != nil {
		return igdDeviceInfo{}, "", "", err
	}
	resolved := base.ResolveReference(rel).String()
	info := igdDeviceInfo{
		Manufacturer: root.Device.Manufacturer,
		ModelName:    root.Device.ModelName,
		ModelNumber:  root.Device.ModelNumber,
		FriendlyName: root.Device.FriendlyName,
	}
	return info, resolved, svcType, nil
}

func findWANService(dev xmlDevice) (string, string) {
	for _, want := range wanServiceTypes {
		for _, svc := range dev.Services {
			if strings.EqualFold(strings.TrimSpace(svc.ServiceType), want) && strings.TrimSpace(svc.ControlURL) != "" {
				return strings.TrimSpace(svc.ServiceType), strings.TrimSpace(svc.ControlURL)
			}
		}
	}
	for _, child := range dev.Devices {
		if st, cu := findWANService(child); st != "" {
			return st, cu
		}
	}
	return "", ""
}

func parseStatusInfo(raw []byte) (string, int, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var connStatus string
	var uptime int
	var foundStatus bool
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", 0, fmt.Errorf("%w: parse GetStatusInfo XML: %v", domain.ErrUnexpectedResponse, err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "NewConnectionStatus":
			var val string
			if err := dec.DecodeElement(&val, &se); err == nil {
				connStatus = strings.TrimSpace(val)
				foundStatus = true
			}
		case "NewUptime":
			var val string
			if err := dec.DecodeElement(&val, &se); err == nil {
				if n, convErr := strconv.Atoi(strings.TrimSpace(val)); convErr == nil && n >= 0 {
					uptime = n
				}
			}
		}
	}
	if !foundStatus {
		return "", 0, fmt.Errorf("%w: missing NewConnectionStatus in GetStatusInfo", domain.ErrUnexpectedResponse)
	}
	return connStatus, uptime, nil
}

func mapWANStatus(raw string) domain.WANStatus {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "connected":
		return domain.WANConnected
	case "disconnected", "unconfigured":
		return domain.WANDisconnected
	case "connecting", "pendingdisconnect", "disconnecting":
		return domain.WANConnecting
	default:
		return domain.WANUnknown
	}
}

func validateLocalURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid UPnP URL: %w", err)
	}
	if parsed.Scheme != "http" {
		return fmt.Errorf("refusing non-http UPnP URL scheme %q", parsed.Scheme)
	}
	if !isLocalHost(parsed.Hostname()) {
		return fmt.Errorf("refusing non-LAN UPnP host %q", parsed.Hostname())
	}
	return nil
}

func isLocalHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		return ip4[0] == 10 ||
			(ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) ||
			(ip4[0] == 192 && ip4[1] == 168)
	}
	return false
}
