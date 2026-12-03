package config

import (
	"testing"

	"github.com/spf13/pflag"
)

func TestSetFromFlags(t *testing.T) {
	t.Setenv("QNQ_SERVER_HOST", "env-host")
	t.Setenv("QNQ_SERVER_PORT", "3000")

	flags := pflag.NewFlagSet("run", pflag.ContinueOnError)
	flags.String("host", "", "")
	flags.Int("port", 0, "")
	if err := flags.Set("host", "flag-host"); err != nil {
		t.Fatal(err)
	}

	v := NewConfig()
	SetDefaults(v)
	SetFromEnv(v)
	if err := SetFromFlags(v, flags); err != nil {
		t.Fatal(err)
	}

	if got := v.GetString("server.host"); got != "flag-host" {
		t.Errorf("server.host = %q, want %q", got, "flag-host")
	}
	if got := v.GetInt("server.port"); got != 3000 {
		t.Errorf("server.port = %d, want %d", got, 3000)
	}
}
