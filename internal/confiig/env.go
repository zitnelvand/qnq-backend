package config

import (
	"strings"

	"github.com/spf13/viper"
)

func SetFromEnv(v *viper.Viper) {
	v.SetEnvPrefix("QNQ")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
}
