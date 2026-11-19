package driftstack

// AgentMessageStillRunning and AgentStepsStillRunning are hand-maintained
// against the published OpenAPI document (packages/sdk-python/openapi.json in
// the monorepo). This test pins each struct's JSON field names, and which of
// them are omitempty, to the schema's properties and required list, so a field
// the server adds or drops fails here. Outside the monorepo (the mirrored
// module) the document is not there and the test is skipped.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func stillRunningSchema(t *testing.T, name string) (props []string, required map[string]bool) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "sdk-python", "openapi.json"))
	if os.IsNotExist(err) {
		t.Skip("openapi.json is only in the monorepo")
	}
	if err != nil {
		t.Fatalf("read openapi.json: %v", err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
				Required   []string                   `json:"required"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse openapi.json: %v", err)
	}
	s, ok := doc.Components.Schemas[name]
	if !ok {
		t.Fatalf("%s is not in openapi.json", name)
	}
	for k := range s.Properties {
		props = append(props, k)
	}
	sort.Strings(props)
	required = map[string]bool{}
	for _, k := range s.Required {
		required[k] = true
	}
	return props, required
}

func checkStillRunningFields(t *testing.T, name string, v any) {
	t.Helper()
	props, required := stillRunningSchema(t, name)
	rt := reflect.TypeOf(v)
	var got []string
	for i := 0; i < rt.NumField(); i++ {
		tag := rt.Field(i).Tag.Get("json")
		parts := strings.Split(tag, ",")
		field := parts[0]
		omitempty := len(parts) > 1 && parts[1] == "omitempty"
		got = append(got, field)
		if omitempty == required[field] {
			t.Errorf("%s.%s: omitempty=%v but required in the schema=%v", name, field, omitempty, required[field])
		}
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, props) {
		t.Errorf("%s fields = %v, schema properties = %v", name, got, props)
	}
}

func TestAgentMessageStillRunningCarriesThePublishedFields(t *testing.T) {
	checkStillRunningFields(t, "AgentMessageStillRunning", AgentMessageStillRunning{})
}

func TestAgentStepsStillRunningCarriesThePublishedFields(t *testing.T) {
	checkStillRunningFields(t, "AgentStepsStillRunning", AgentStepsStillRunning{})
}
