package prerun

import (
	"fmt"
	"time"

	"github.com/adviserlabs/cli/golang/utils/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cobra"
)

func Authenticate(_ *cobra.Command, _ []string) error {
	if !config.IsSet(config.AccessToken) {
		return fmt.Errorf("Please log in with `adviser login`")
	}

	token, _, err := jwt.NewParser().ParseUnverified(config.GetString(config.AccessToken), jwt.MapClaims{})
	if err != nil {
		return fmt.Errorf("Invalid token format. Please log in again with `adviser login`.")
	}

	// Check if token has expired
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if exp, ok := claims["exp"].(float64); ok {
			expirationTime := time.Unix(int64(exp), 0)
			if time.Now().After(expirationTime) {
				return fmt.Errorf("Your session has expired. Please log in again with `adviser login`.")
			}
		}
	}

	return nil
}
