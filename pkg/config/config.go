package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

const (
	dir  = ".adviser"
	file = "config"
)

// Supported config keys for $HOME/.adviser/config which can be overridden by their corresponding
// UPPER_CAMEL_CASE environment variables and can optionally be supplied in a $PWD/.env file
const (
	AWSAccessKeyID          = "aws_access_key_id"
	AWSSecretAccessKey      = "aws_secret_access_key"
	AWSSessionToken         = "aws_session_token"
	AccessToken             = "access_token"
	DefaultCustEmail        = "default_cust_email"
	DefaultCustName         = "default_cust_name"
	DefaultCustOrganization = "default_cust_organization"
	Expiration              = "expiration"
	RefreshToken            = "refresh_token"
)

// The read-only configuration is overridden by environment variables and the $PWD/.env file
// The writable configuration is the configuration file source-of-truth and is not overridden by environment variables
var (
	r = viper.New()
	w = viper.New()
)

func Load() error {
	path, err := createConfigFile()
	if err != nil {
		return err
	}

	// Load existing configuration into Viper
	for _, v := range []*viper.Viper{r, w} {
		v.AddConfigPath(fmt.Sprintf("$HOME/%s", dir))
		v.SetConfigName(file)
		v.SetConfigType("json")

		if err := v.ReadInConfig(); err != nil {
			return fmt.Errorf("could not read config in to %s: %v", path, err)
		}
	}

	// Load environment variables into the read-only Viper configuration
	r.AutomaticEnv()

	return nil
}

func createConfigFile() (string, error) {
	path, err := getPath()
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return "", fmt.Errorf("could not create %s: %v", dir, err)
		}
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		if _, err := os.Create(path); err != nil {
			return "", fmt.Errorf("could not create %s: %v", path, err)
		}
		if err := os.WriteFile(path, []byte("{}"), os.ModePerm); err != nil {
			return "", fmt.Errorf("could not write to %s: %v", path, err)
		}
	}

	return path, nil
}

func getPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not get home directory: %v", err)
	}

	return filepath.Join(home, dir, file), nil
}

func ConfigFileUsed() string {
	return r.ConfigFileUsed()
}

func GetString(key string) string {
	return r.GetString(key)
}

func GetTime(key string) time.Time {
	return r.GetTime(key)
}

func IsSet(key string) bool {
	return r.IsSet(key)
}

// Reset is not available in *viper.Viper, so completely remove the file.
func Reset() error {
	path, err := getPath()
	if err != nil {
		return err
	}

	return os.RemoveAll(path)
}

func Set(key string, val any) {
	r.Set(key, val)
	w.Set(key, val)
}

func WriteConfig() error {
	if err := w.WriteConfig(); err != nil {
		return fmt.Errorf("could not write config to %s: %v", w.ConfigFileUsed(), err)
	}

	return nil
}
