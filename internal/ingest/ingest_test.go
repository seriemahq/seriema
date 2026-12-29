package ingest

import (
	"errors"
	"testing"
)

func TestAlertmanagerAndGrafana(t *testing.T) {
	body := []byte(`{"version":"4","status":"firing","alerts":[
		{"status":"firing","labels":{"alertname":"DiskFull","severity":"critical"},
		 "annotations":{"summary":"Disk full on db01","description":"95% used"},
		 "generatorURL":"http://prom/graph","fingerprint":"abc"},
		{"status":"resolved","labels":{"alertname":"HighCPU"},"annotations":{},"fingerprint":"def"}]}`)
	for _, kind := range []string{"alertmanager", "grafana"} {
		got, err := Parse(kind, body)
		if err != nil || len(got) != 2 {
			t.Fatalf("%s: %v %v", kind, got, err)
		}
		a, b := got[0], got[1]
		if a.DedupKey != "abc" || a.Title != "Disk full on db01" || a.Details != "95% used" || a.Priority != 1 ||
			a.SourceURL != "http://prom/graph" || a.Resolved {
			t.Fatalf("first = %+v", a)
		}
		if b.Title != "HighCPU" || b.Priority != 3 || !b.Resolved {
			t.Fatalf("second = %+v", b)
		}
	}
}

func TestGeneric(t *testing.T) {
	got, err := Parse("generic", []byte(`{"status":"firing","dedupKey":"d1","title":"Disk","priority":2}`))
	if err != nil || got[0].DedupKey != "d1" || got[0].Priority != 2 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestSourceURLMustBeHTTP(t *testing.T) {
	got, _ := Parse("alertmanager", []byte(`{"alerts":[{"status":"firing","labels":{"alertname":"x"},
		"fingerprint":"f","generatorURL":"javascript:alert(1)"}]}`))
	if got[0].SourceURL != "" {
		t.Fatal("unsafe URL kept")
	}
}

func TestInvalid(t *testing.T) {
	for kind, body := range map[string]string{
		"alertmanager": `{"alerts":[]}`,
		"grafana":      `{"alerts":[{"status":"firing"}]}`,
		"generic":      `{"status":"firing","title":"no key"}`,
		"other":        `{}`,
	} {
		if _, err := Parse(kind, []byte(body)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", kind, err)
		}
	}
}

func TestGrafanaGraphLinksAreKept(t *testing.T) {
	got, err := Parse("grafana", []byte(`{"alerts":[{"status":"firing","fingerprint":"f","labels":{"alertname":"x"},
		"dashboardURL":"https://g.test/d/1","panelURL":"javascript:1"}]}`))
	if err != nil || got[0].Annotations["dashboard_url"] != "https://g.test/d/1" || got[0].Annotations["panel_url"] != "" {
		t.Fatalf("%v %v", got, err)
	}
}
