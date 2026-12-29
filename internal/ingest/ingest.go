// Package ingest turns what monitoring tools send into alerts.
package ingest

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

var ErrInvalid = errors.New("invalid payload")

type Alert struct {
	DedupKey, Title, Details, SourceURL string
	Priority                            int
	Resolved                            bool
	Labels, Annotations                 map[string]string
}

var severities = map[string]int{"critical": 1, "error": 2, "warning": 3, "info": 4}

const maxBatch = 500

func Parse(kind string, body []byte) ([]Alert, error) {
	switch kind {
	case "alertmanager", "grafana":
		return prometheus(body)
	case "generic":
		return generic(body)
	}
	return nil, ErrInvalid
}

// Grafana's webhook follows the Alertmanager shape.
func prometheus(body []byte) ([]Alert, error) {
	var in struct {
		Alerts []struct {
			Status, Fingerprint, GeneratorURL string
			DashboardURL, PanelURL            string // sent by Grafana
			Labels, Annotations               map[string]string
		}
	}
	if json.Unmarshal(body, &in) != nil || len(in.Alerts) == 0 || len(in.Alerts) > maxBatch {
		return nil, ErrInvalid
	}
	out := make([]Alert, len(in.Alerts))
	for i, a := range in.Alerts {
		title := cmp.Or(a.Annotations["summary"], a.Labels["alertname"])
		if a.Fingerprint == "" || title == "" || (a.Status != "firing" && a.Status != "resolved") {
			return nil, ErrInvalid
		}
		for key, link := range map[string]string{"dashboard_url": a.DashboardURL, "panel_url": a.PanelURL} {
			if link = safeURL(link); link != "" {
				if a.Annotations == nil {
					a.Annotations = map[string]string{}
				}
				a.Annotations[key] = link
			}
		}
		out[i] = Alert{DedupKey: a.Fingerprint, Title: title, Details: a.Annotations["description"],
			SourceURL: safeURL(a.GeneratorURL), Priority: cmp.Or(severities[strings.ToLower(a.Labels["severity"])], 3),
			Resolved: a.Status == "resolved", Labels: a.Labels, Annotations: a.Annotations}
	}
	return out, nil
}

func generic(body []byte) ([]Alert, error) {
	var in struct {
		Status, DedupKey, Title, Details, URL string
		Priority                              int
		Labels, Annotations                   map[string]string
	}
	if json.Unmarshal(body, &in) != nil || in.DedupKey == "" || in.Priority < 0 || in.Priority > 5 ||
		!slices.Contains([]string{"firing", "resolved"}, in.Status) ||
		(in.Title == "" && in.Status == "firing") {
		return nil, ErrInvalid
	}
	return []Alert{{DedupKey: in.DedupKey, Title: in.Title, Details: in.Details, SourceURL: safeURL(in.URL),
		Priority: cmp.Or(in.Priority, 3), Resolved: in.Status == "resolved", Labels: in.Labels, Annotations: in.Annotations}}, nil
}

// The URL becomes a link in the page, so only web addresses are kept.
func safeURL(u string) string {
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u
	}
	return ""
}
