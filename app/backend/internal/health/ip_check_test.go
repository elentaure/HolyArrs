package health

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/downloads"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

func TestIPCheckWarnsOnlyWhenAskedAndTheSame(t *testing.T) {
	ctx := context.Background()
	s := ipStore(t)
	set := func(v string) {
		t.Helper()
		if err := s.Write(ctx, func(tx *sql.Tx) error {
			return database.PutSetting(tx, "this_app", ipSetting, v, domain.System, time.Now())
		}); err != nil {
			t.Fatal(err)
		}
	}
	asked := 0
	var ownErr error
	now := time.Now()
	c := &IPCheck{Store: s, Now: func() time.Time { return now },
		Own: func(context.Context) ([]string, error) { asked++; return []string{"203.0.113.9"}, ownErr },
		Downloaders: func(context.Context) ([]downloads.ExternalIP, error) {
			return []downloads.ExternalIP{{Name: "bare", IPs: []string{"203.0.113.9"}}, {Name: "vpn", IPs: []string{"198.51.100.7"}}, {Name: "new", IPs: []string{}}}, nil
		}}
	e := &Engine{Store: s, IP: c}

	if rs, err := e.ipCheck(ctx); err != nil || rs != nil || asked != 0 {
		t.Fatalf("unsaved (show) must not warn: %v %v %d", rs, err, asked)
	}
	set(ipWarn)
	rs, err := e.ipCheck(ctx)
	if err != nil || len(rs) != 2 || rs[0].State != Warning || rs[1].State != OK {
		t.Fatalf("%+v %v", rs, err)
	}
	if strings.Contains(rs[0].Message, "203.0.113") {
		t.Fatalf("an Alert message must not carry the address: %s", rs[0].Message)
	}
	// A failed lookup keeps the last good answer.
	now, ownErr = now.Add(ipFresh), errors.New("down")
	if v, err := c.View(ctx); err != nil || v.OwnState != "ok" || !slices.Equal(v.Own, []string{"203.0.113.9"}) || asked != 2 {
		t.Fatalf("%+v %v %d", v, err, asked)
	}
	// Without the metadata server nothing is known and nothing warns.
	now, ownErr = now.Add(ipRetry), metadata.ErrSourceOff
	if rs, err := e.ipCheck(ctx); err != nil || rs != nil {
		t.Fatalf("%v %v", rs, err)
	}
	set(ipOff)
	before := asked
	if v, err := c.View(ctx); err != nil || v.OwnState != "" || len(v.Downloaders) != 0 || asked != before {
		t.Fatalf("off must ask nothing: %+v %v", v, err)
	}
}

func TestIPCheckEnvOffUntilSaved(t *testing.T) {
	t.Setenv("HOLYARRS_IP_CHECK", "off")
	if got := (&IPCheck{Store: ipStore(t)}).Setting(context.Background()); got != ipOff {
		t.Fatal(got)
	}
}

func ipStore(t *testing.T) *database.Store {
	t.Helper()
	s, err := database.Open(t.TempDir(), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}
