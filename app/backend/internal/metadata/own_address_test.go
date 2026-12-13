package metadata

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestAddressesFromAsksWithoutACredential(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/ip" || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"ip":"::ffff:203.0.113.9"}`))
	}))
	defer srv.Close()
	got, err := addressesFrom(context.Background(), srv.URL, func(net.IP) bool { return true })
	if err != nil || !slices.Equal(got, []string{"203.0.113.9"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestOwnAddressesOnlyWithTheHolyArrsServer(t *testing.T) {
	h := &Hosted{Modes: NewModes(func(k string) string {
		if k == EnvMode {
			return "off"
		}
		return ""
	})}
	if _, err := h.OwnAddresses(context.Background()); !errors.Is(err, ErrSourceOff) {
		t.Fatalf("got %v", err)
	}
}
