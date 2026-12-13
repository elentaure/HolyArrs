package metadata

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"
)

// addressTimeout bounds one "what is my address" call.
const addressTimeout = 5 * time.Second

// OwnAddresses asks the metadata server which public address this install
// comes from, once over IPv4 and once over IPv6 (a network may have only
// one). The call carries no credential. It answers ErrSourceOff unless
// details come from the HolyArrs server.
func (h *Hosted) OwnAddresses(ctx context.Context) ([]string, error) {
	if h.Modes != nil && !h.Modes.Server() {
		return nil, ErrSourceOff
	}
	allow := outbound.PublicOnly
	if h.allowLocal {
		allow = outbound.MetadataServiceLocal
	}
	return addressesFrom(ctx, h.Service.Base(), allow)
}

func addressesFrom(ctx context.Context, base string, allow func(net.IP) bool) ([]string, error) {
	var (
		wg   sync.WaitGroup
		ips  [2]string
		errs [2]error
	)
	for i, network := range []string{"tcp4", "tcp6"} {
		wg.Add(1)
		go func(i int, network string) {
			defer wg.Done()
			ips[i], errs[i] = addressOver(ctx, base, network, allow)
		}(i, network)
	}
	wg.Wait()
	out := []string{}
	for _, ip := range ips {
		if ip != "" && !slices.Contains(out, ip) {
			out = append(out, ip)
		}
	}
	if len(out) == 0 {
		return nil, errs[0]
	}
	return out, nil
}

func addressOver(ctx context.Context, base, network string, allow func(net.IP) bool) (string, error) {
	dialer := outbound.BuiltinDialer(allow)
	tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
		return dialer(ctx, network, addr)
	}}
	cl := &http.Client{Timeout: addressTimeout, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/ip", nil)
	if err != nil {
		return "", err
	}
	res, err := cl.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var body struct {
		IP string `json:"ip"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1024)).Decode(&body) != nil {
		return "", ErrServiceBusy
	}
	ip, err := netip.ParseAddr(body.IP)
	if err != nil {
		return "", ErrServiceBusy
	}
	return ip.Unmap().String(), nil
}
