package config

import "testing"

func TestSetDefaults(t *testing.T) {
	v := NewConfig()
	SetDefaults(v)

	if got := v.GetString("server.host"); got != "localhost" {
		t.Errorf("server.host = %q, want %q", got, "localhost")
	}

	if got := v.GetInt("server.port"); got != 8080 {
		t.Errorf("server.port = %d, want %d", got, 8080)
	}
}
