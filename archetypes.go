package driftstack

import "context"

// PublicArchetype is one customer-selectable device/iOS/browser combination.
type PublicArchetype struct {
	ID           string `json:"id"`
	DisplayLabel string `json:"display_label"`
	Device       string `json:"device"`
	IOSVersion   string `json:"ios_version"`
	// IOSDisplay is the iOS version to show a person (for example "26.5"). From
	// iOS 26 on, Safari freezes the OS token in its user agent at 18.x, so
	// IOSVersion no longer names the version the phone runs. Empty from an older
	// server and when IOSVersion already is that version: show IOSVersion. Match
	// and filter on ID or IOSVersion, never on this.
	IOSDisplay string `json:"ios_display,omitempty"`
	// SafariVersion is always a Safari release. On a Chrome entry it is the
	// Safari release Chrome for iPhone is built on, never the Chrome version:
	// that is BrowserVersion.
	SafariVersion string `json:"safari_version"`
	// Browser is the browser the entry runs: currently "safari" or "chrome"
	// (Chrome for iPhone); "other" is a browser the server cannot name yet. An
	// open string: treat a value you do not know as another browser. Empty from
	// a server older than the field; such an entry is Safari.
	Browser string `json:"browser,omitempty"`
	// BrowserVersion is that browser's version: SafariVersion on a Safari
	// entry, the Chrome version ("149") on a Chrome entry. Empty from an older
	// server and on an "other" entry.
	BrowserVersion string `json:"browser_version,omitempty"`
	Status         string `json:"status"`
	// Deprecated: there is no default device; IsDefault is false on every entry.
	IsDefault bool `json:"is_default"`
	// Served says whether a new profile or session naming this device can be
	// created right now (open for new profiles and not known to be run by no
	// connected machine; true also while no machine is connected). Only on a
	// request sent with an API key; nil without one, from a server older than
	// the field, or where it is not switched on yet.
	Served *bool `json:"served,omitempty"`
}

// ListArchetypesResponse contains the complete public catalog. DefaultArchetypeID is
// deprecated: there is no default device (see GET /v1/archetypes).
type ListArchetypesResponse struct {
	// Deprecated: there is no default device; this is not what a create without an Archetype gets.
	DefaultArchetypeID string            `json:"default_archetype_id"`
	Data               []PublicArchetype `json:"data"`
}

// ArchetypesResource handles the public server-authoritative archetype catalog.
type ArchetypesResource struct {
	client *Client
}

// List returns every customer-selectable archetype.
func (r *ArchetypesResource) List(ctx context.Context) (*ListArchetypesResponse, error) {
	var out ListArchetypesResponse
	if err := r.client.do(ctx, requestOptions{
		method: "GET",
		path:   "/v1/archetypes",
		out:    &out,
	}); err != nil {
		return nil, err
	}
	return &out, nil
}
