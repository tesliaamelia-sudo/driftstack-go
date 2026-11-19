package driftstack

import (
	"encoding/json"
	"testing"
)

// The profile's typing speed on the wire: set, cleared to natural
// (null), left alone (nothing sent), and a set beside its Clear flag refused.
func TestProfileTypingSpeedWire(t *testing.T) {
	m := 1.25
	cases := []struct {
		name string
		req  UpdateProfileRequest
		want string
	}{
		{"preset", UpdateProfileRequest{TypingSpeed: &ProfileTypingSpeed{Preset: "slower"}}, `{"typing_speed":{"preset":"slower"}}`},
		{"custom", UpdateProfileRequest{TypingSpeed: &ProfileTypingSpeed{Preset: "custom", Multiplier: &m}}, `{"typing_speed":{"preset":"custom","multiplier":1.25}}`},
		{"clear", UpdateProfileRequest{ClearTypingSpeed: true}, `{"typing_speed":null}`},
		{"alone", UpdateProfileRequest{}, `{}`},
	}
	for _, c := range cases {
		got, err := json.Marshal(c.req)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if string(got) != c.want {
			t.Fatalf("%s: got %s want %s", c.name, got, c.want)
		}
	}
	if _, err := json.Marshal(UpdateProfileRequest{TypingSpeed: &ProfileTypingSpeed{Preset: "slower"}, ClearTypingSpeed: true}); err == nil {
		t.Fatal("set + clear must be refused")
	}
	var p Profile
	if err := json.Unmarshal([]byte(`{"typing_speed":{"preset":"much_slower","multiplier":2.5}}`), &p); err != nil {
		t.Fatal(err)
	}
	if p.TypingSpeed == nil || p.TypingSpeed.Preset != "much_slower" || *p.TypingSpeed.Multiplier != 2.5 {
		t.Fatalf("decoded %+v", p.TypingSpeed)
	}
	var s AgentSession
	if err := json.Unmarshal([]byte(`{"typing_speed_multiplier":1}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.TypingSpeedMultiplier == nil || *s.TypingSpeedMultiplier != 1 {
		t.Fatal("a capable natural session reports 1")
	}
}
