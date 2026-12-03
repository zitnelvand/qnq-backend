package config

import (
	"testing"
)

func TestSetFromEnv(t *testing.T) {
	t.Setenv("QNQ_SERVER_HOST", "localhost")
	t.Setenv("QNQ_SERVER_PORT", "3000")

	v := NewConfig()
	SetFromEnv(v)

	if got := v.GetString("server.host"); got != "localhost" {
		t.Errorf("server.host = %q, want %q", got, "localhost")
	}

	if got := v.GetInt("server.port"); got != 3000 {
		t.Errorf("server.port = %d, want %d", got, 3000)
	}
}
