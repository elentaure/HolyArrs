package health

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/downloads"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// The IP check shows the public address HolyArrs and its torrent clients use,
// to tell whether downloads go through a VPN. No service can say that an
// address belongs to a VPN, so the one thing it warns about is a torrent
// client with the same address as HolyArrs, and only when asked to.
const (
	ipSetting = "ip_check"
	ipShow    = "show" // the default
	ipWarn    = "warn"
	ipOff     = "off"

	ipFresh = 5 * time.Minute // how long HolyArrs' own address is kept
	ipRetry = time.Minute     // the wait after a failed lookup
)

// IPCheck reads the addresses.
type IPCheck struct {
	Store *database.Store
	// Own asks which address HolyArrs comes from. metadata.ErrSourceOff
	// means the metadata server is not used, so there is no one to ask.
	Own func(ctx context.Context) ([]string, error)
	// Downloaders lists the torrent clients' own answers.
	Downloaders func(ctx context.Context) ([]downloads.ExternalIP, error)
	// Now is the clock (nil means time.Now).
	Now func() time.Time

	mu     sync.Mutex
	own    []string // the last good answer
	asked  time.Time
	failed bool
}

// IPView is the answer of GET /settings/ip-check.
type IPView struct {
	Setting string `json:"setting"` // show, warn or off
	// Own is HolyArrs' public address (one for IPv4 and one for IPv6 at most).
	Own []string `json:"own"`
	// OwnState is ok, no_server, failed, or "" when the check is off.
	OwnState    string         `json:"own_state"`
	Downloaders []IPDownloader `json:"downloaders"`
}

// IPDownloader is one torrent client's address; Same says HolyArrs has it too.
type IPDownloader struct {
	Name string   `json:"name"`
	IPs  []string `json:"ips"`
	Same bool     `json:"same"`
}

// Setting is the saved choice; unsaved, HOLYARRS_IP_CHECK=off turns it off.
func (c *IPCheck) Setting(ctx context.Context) string {
	var v string
	_ = c.Store.Read().QueryRowContext(ctx, "SELECT value FROM settings WHERE grp = 'this_app' AND key = ?", ipSetting).Scan(&v)
	switch v {
	case ipShow, ipWarn, ipOff:
		return v
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("HOLYARRS_IP_CHECK")), ipOff) {
		return ipOff
	}
	return ipShow
}

// ownAddresses answers from the cache while it is fresh. A failed lookup
// keeps the last good answer.
func (c *IPCheck) ownAddresses(ctx context.Context) ([]string, string) {
	if c.Own == nil {
		return []string{}, "no_server"
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if c.Now != nil {
		now = c.Now()
	}
	wait := ipFresh
	if c.failed {
		wait = ipRetry
	}
	if c.asked.IsZero() || now.Sub(c.asked) >= wait {
		got, err := c.Own(context.WithoutCancel(ctx))
		if errors.Is(err, metadata.ErrSourceOff) {
			c.own, c.asked = nil, time.Time{}
			return []string{}, "no_server"
		}
		c.asked, c.failed = now, err != nil
		if err == nil {
			c.own = got
		}
	}
	if c.own == nil {
		return []string{}, "failed"
	}
	return slices.Clone(c.own), "ok"
}

// View reads the addresses; with the check off, nothing is asked anywhere.
func (c *IPCheck) View(ctx context.Context) (IPView, error) {
	v := IPView{Setting: c.Setting(ctx), Own: []string{}, Downloaders: []IPDownloader{}}
	if v.Setting == ipOff {
		return v, nil
	}
	v.Own, v.OwnState = c.ownAddresses(ctx)
	if c.Downloaders == nil {
		return v, nil
	}
	ds, err := c.Downloaders(ctx)
	if err != nil {
		return v, err
	}
	for _, d := range ds {
		v.Downloaders = append(v.Downloaders, IPDownloader{Name: d.Name, IPs: d.IPs,
			Same: slices.ContainsFunc(d.IPs, func(ip string) bool { return slices.Contains(v.Own, ip) })})
	}
	return v, nil
}

// ipCheck is the check's row per torrent client, only with "warn" picked. The
// message carries no address, since Alerts send it elsewhere.
func (e *Engine) ipCheck(ctx context.Context) ([]Result, error) {
	if e.IP == nil || e.IP.Setting(ctx) != ipWarn {
		return nil, nil
	}
	v, err := e.IP.View(ctx)
	if err != nil {
		return nil, err
	}
	var out []Result
	seen := map[string]int{}
	for _, d := range v.Downloaders {
		if len(d.IPs) == 0 || v.OwnState != "ok" {
			continue
		}
		key := "ip_check:" + d.Name
		if seen[d.Name]++; seen[d.Name] > 1 {
			key += ":" + strconv.Itoa(seen[d.Name])
		}
		r := Result{Key: key, Kind: ipSetting, Subject: d.Name, State: OK}
		if d.Same {
			r.State, r.Message = Warning, fmt.Sprintf("%s downloads from the same public address as HolyArrs, so no separate VPN is in front of it", d.Name)
		}
		out = append(out, r)
	}
	return out, nil
}

// ipRoutes mounts GET and PUT /settings/ip-check.
func (h *Handlers) ipRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/settings/ip-check", h.getIP)
	m.HandleFunc("PUT /api/v1/settings/ip-check", h.putIP)
}

func (h *Handlers) getIP(w http.ResponseWriter, r *http.Request) {
	if h.IP == nil {
		webserver.Fail(w, http.StatusNotFound, "the address check is not running")
		return
	}
	v, err := h.IP.View(r.Context())
	if err != nil {
		webserver.Internal(w, "api", err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, v)
}

func (h *Handlers) putIP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Setting string `json:"setting"`
	}
	if h.IP == nil || !webserver.Decode(w, r, &in, `send {"setting": "show"}, "warn" or "off"`) {
		return
	}
	if in.Setting != ipShow && in.Setting != ipWarn && in.Setting != ipOff {
		webserver.Fail(w, http.StatusBadRequest, `setting is "show", "warn" or "off"`)
		return
	}
	ctx := r.Context()
	if err := h.Store.Write(ctx, func(tx *sql.Tx) error {
		return database.PutSetting(tx, "this_app", ipSetting, in.Setting, webserver.Actor(ctx), time.Now().UTC())
	}); err != nil {
		webserver.Internal(w, "api", err)
		return
	}
	h.getIP(w, r)
}
