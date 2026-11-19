package driftstack

import (
	"encoding/json"
	"testing"
)

// The session read's viewport on the wire: a reported pair decodes to its
// width and height; null (not reported yet, or the session has ended) and an
// absent key (an older server, or a list or create answer) both read as nil.
func TestAgentSessionViewportWire(t *testing.T) {
	var s AgentSession
	if err := json.Unmarshal([]byte(`{"id":"agt_1","viewport":{"width":402,"height":714}}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Viewport == nil || s.Viewport.Width != 402 || s.Viewport.Height != 714 {
		t.Fatalf("decoded %+v", s.Viewport)
	}
	for _, body := range []string{`{"id":"agt_1","viewport":null}`, `{"id":"agt_1"}`} {
		var n AgentSession
		if err := json.Unmarshal([]byte(body), &n); err != nil {
			t.Fatal(err)
		}
		if n.Viewport != nil {
			t.Fatalf("%s: decoded %+v, want nil", body, n.Viewport)
		}
	}
	out, err := json.Marshal(AgentSessionViewport{Width: 430, Height: 775})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"width":430,"height":775}` {
		t.Fatalf("encoded %s", out)
	}
}
