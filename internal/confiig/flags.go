package config

import (
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func SetFromFlags(v *viper.Viper, flags *pflag.FlagSet) error {
	if err := v.BindPFlag("server.host", flags.Lookup("host")); err != nil {
		return err
	}
	return v.BindPFlag("server.port", flags.Lookup("port"))
}
