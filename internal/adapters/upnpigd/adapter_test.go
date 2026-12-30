package upnpigd

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Quiarom/gavetero/internal/domain"
)

const sampleIGDXML = `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
  <device>
    <deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType>
    <friendlyName>TP-Link Archer AX55</friendlyName>
    <manufacturer>TP-Link</manufacturer>
    <modelName>Archer AX55</modelName>
    <modelNumber>1.0</modelNumber>
    <deviceList>
      <device>
        <deviceType>urn:schemas-upnp-org:device:WANDevice:1</deviceType>
        <deviceList>
          <device>
            <deviceType>urn:schemas-upnp-org:device:WANConnectionDevice:1</deviceType>
            <serviceList>
              <service>
                <serviceType>urn:schemas-upnp-org:service:WANIPConnection:1</serviceType>
                <controlURL>/ctl/IPConn</controlURL>
              </service>
            </serviceList>
          </device>
        </deviceList>
      </device>
    </deviceList>
  </device>
</root>`

func newMockIGDServer(t *testing.T, mappingCount int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/gatedesc.xml":
			w.Header().Set("Content-Type", "text/xml")
			_, _ = w.Write([]byte(sampleIGDXML))
		case "/ctl/IPConn":
			action := r.Header.Get("SOAPACTION")
			body, _ := io.ReadAll(r.Body)
			switch {
			case strings.Contains(action, "GetStatusInfo"):
				w.Header().Set("Content-Type", "text/xml")
				_, _ = w.Write([]byte(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:GetStatusInfoResponse xmlns:u="urn:schemas-upnp-org:service:WANIPConnection:1"><NewConnectionStatus>Connected</NewConnectionStatus><NewUptime>86400</NewUptime></u:GetStatusInfoResponse></s:Body></s:Envelope>`))
			case strings.Contains(action, "GetGenericPortMappingEntry"):
				// Match requested index 0..mappingCount-1.
				for i := 0; i < mappingCount; i++ {
					if strings.Contains(string(body), "<NewPortMappingIndex>"+string(rune('0'+i))+"</NewPortMappingIndex>") {
						w.Header().Set("Content-Type", "text/xml")
						_, _ = w.Write([]byte(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:GetGenericPortMappingEntryResponse xmlns:u="urn:schemas-upnp-org:service:WANIPConnection:1"><NewExternalPort>51820</NewExternalPort></u:GetGenericPortMappingEntryResponse></s:Body></s:Envelope>`))
						return
					}
				}
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`<Fault><errorCode>713</errorCode></Fault>`))
			default:
				w.WriteHeader(http.StatusForbidden)
			}
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestAdapter_IdentifyStatusSecurityAndHonestBoundaries(t *testing.T) {
	srv := newMockIGDServer(t, 2)
	defer srv.Close()

	adapter, err := NewFromDescriptionURL("127.0.0.1", srv.URL+"/gatedesc.xml", 2*time.Second)
	if err != nil {
		t.Fatalf("NewFromDescriptionURL: %v", err)
	}

	ctx := context.Background()

	dev, err := adapter.Identify(ctx)
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}
	if dev.Vendor != "TP-Link" || dev.Model != "Archer AX55" || dev.Provenance != domain.ProvenanceObserved {
		t.Fatalf("unexpected DeviceInfo: %+v", dev)
	}

	st, err := adapter.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.WANStatus != domain.WANConnected || !st.UptimeSecs.Valid || st.UptimeSecs.Value != 86400 {
		t.Fatalf("unexpected RouterStatus: %+v", st)
	}

	if _, err := adapter.Clients(ctx); !errors.Is(err, domain.ErrUnverifiedEndpoint) {
		t.Fatalf("Clients must return ErrUnverifiedEndpoint, got %v", err)
	}

	sec, err := adapter.Security(ctx)
	if err != nil {
		t.Fatalf("Security: %v", err)
	}
	if sec.UPnPEnabled != domain.True || !sec.ActiveUPnPMappings.Valid || sec.ActiveUPnPMappings.Value != 2 {
		t.Fatalf("unexpected UPnP security state: %+v", sec)
	}
	if sec.WPSEnabled != domain.Unknown || sec.DMZEnabled != domain.Unknown || sec.RemoteManagementEnabled != domain.Unknown {
		t.Fatalf("unobservable capabilities must stay Unknown: %+v", sec)
	}

	if _, err := adapter.SecurityCapability(ctx, "wps"); !errors.Is(err, domain.ErrUnverifiedEndpoint) {
		t.Fatalf("SecurityCapability(wps) must return ErrUnverifiedEndpoint, got %v", err)
	}
	upnpSec, err := adapter.SecurityCapability(ctx, "upnp")
	if err != nil || upnpSec.UPnPEnabled != domain.True {
		t.Fatalf("SecurityCapability(upnp) failed: %+v, %v", upnpSec, err)
	}
}

func TestReadOnlySOAPAllowlist_RejectsMutations(t *testing.T) {
	srv := newMockIGDServer(t, 0)
	defer srv.Close()

	adapter, err := NewFromDescriptionURL("127.0.0.1", srv.URL+"/gatedesc.xml", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.ensureDescription(context.Background()); err != nil {
		t.Fatal(err)
	}

	for _, forbidden := range []string{"AddPortMapping", "DeletePortMapping", "ForceTermination", "RequestConnection"} {
		if _, err := adapter.callReadOnlySOAP(context.Background(), forbidden, ""); !errors.Is(err, domain.ErrWriteForbidden) {
			t.Errorf("action %q: got err=%v, want ErrWriteForbidden", forbidden, err)
		}
	}
}

func TestValidateLocalURL_RejectsPublicHosts(t *testing.T) {
	if _, err := NewFromDescriptionURL("8.8.8.8", "http://8.8.8.8:49152/gatedesc.xml", time.Second); err == nil {
		t.Fatal("expected public UPnP URL to be rejected")
	}
}
