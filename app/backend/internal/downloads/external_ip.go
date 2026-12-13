package downloads

import (
	"context"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// ExternalIP is the public address one Downloader says it has.
type ExternalIP struct {
	Name string   `json:"name"`
	IPs  []string `json:"ips"`
}

// ExternalIPs lists the qBittorrent Downloaders with the public address each
// reports, empty while it does not know one.
func (a *Web) ExternalIPs(ctx context.Context) ([]ExternalIP, error) {
	views, err := a.eachClient(ctx, func(d domain.Downloader, e Engine, v *ClientView) error {
		if d.Adapter != "qbittorrent" {
			return nil
		}
		return asController(e, func(c Controller) error {
			if a.DLSync != nil {
				if st, ok := a.DLSync.ClientStatus(d.ID); ok {
					v.Status = &st
					return nil
				}
			}
			st, err := c.Status(ctx)
			if err == nil {
				v.Status = &st
			}
			return err
		})
	})
	if err != nil {
		return nil, err
	}
	out := []ExternalIP{}
	for _, v := range views {
		if v.Kind != "qbittorrent" {
			continue
		}
		x := ExternalIP{Name: v.Name, IPs: []string{}}
		if v.Status != nil {
			for _, ip := range v.Status.ExternalIPs {
				if ip != "" {
					x.IPs = append(x.IPs, ip)
				}
			}
		}
		out = append(out, x)
	}
	return out, nil
}
