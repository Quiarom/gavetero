package cmd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeRouterBaseURL_Sercomm(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/data/user_lang.json" {
			_, _ = w.Write([]byte(`{"fw_version":"AT904X-1.0","salt":"abc"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	got := probeRouterBaseURL("192.168.1.1", srv.URL)
	if got.FamilyHint != "sercomm" {
		t.Fatalf("got family %q, want sercomm", got.FamilyHint)
	}
}

func TestProbeRouterBaseURL_ModernTPLink(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/webpages/login.html" {
			_, _ = w.Write([]byte(`<html><title>TP-Link Archer AX55</title><script src="su.min.js"></script></html>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	got := probeRouterBaseURL("192.168.0.1", srv.URL)
	if got.FamilyHint != "tplink-modern" {
		t.Fatalf("got family %q, want tplink-modern", got.FamilyHint)
	}
}

func TestProbeRouterBaseURL_TPLinkUserRpm(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login.htm" {
			_, _ = w.Write([]byte(`<html><title>TP-LINK Wireless Router WR841N</title></html>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	got := probeRouterBaseURL("192.168.1.1", srv.URL)
	if got.FamilyHint != "tplink-userrpm" {
		t.Fatalf("got family %q, want tplink-userrpm", got.FamilyHint)
	}
}

func TestProbeRouterBaseURL_Asus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_, _ = w.Write([]byte(`<html><title>ASUSWRT Login</title></html>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	got := probeRouterBaseURL("192.168.50.1", srv.URL)
	if got.FamilyHint != "asus" {
		t.Fatalf("got family %q, want asus", got.FamilyHint)
	}
}

func TestAttachUPnPRecommendationAndRender(t *testing.T) {
	probe := routerProbe{
		Host:             "192.168.0.1",
		Reachable:        false,
		AdapterAvailable: availableAdaptersList,
	}
	attachUPnPRecommendation(&probe, "http://192.168.0.1:49152/gatedesc.xml")
	if !probe.Reachable {
		t.Fatal("expected probe.Reachable=true when UPnP IGD is found")
	}
	if probe.UPnPIGD != "http://192.168.0.1:49152/gatedesc.xml" {
		t.Fatalf("unexpected UPnPIGD: %q", probe.UPnPIGD)
	}
	if len(probe.Recommended) == 0 || !strings.Contains(probe.Recommended[0], "--live --upnp --host 192.168.0.1") {
		t.Fatalf("missing --upnp recommendation: %+v", probe.Recommended)
	}

	var buf bytes.Buffer
	renderDetectHuman(&buf, "192.168.0.1", probe)
	out := buf.String()
	if !strings.Contains(out, "UPnP IGD:") || !strings.Contains(out, "upnpigd") {
		t.Fatalf("expected UPnP IGD in rendered output:\n%s", out)
	}
}
