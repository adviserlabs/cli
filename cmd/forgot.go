package cmd

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/spf13/cobra"
)

func NewCliForgotCmd() *cobra.Command {
	log := logger.GetLogger()

	forgotCmd := &cobra.Command{
		Use:   "forgot",
		Short: "Reset forgotten password via web browser",
		Long:  "Opens the forgotten-password reset page in your default web browser",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running CLI forgot command to open Auth0 page for password resets.")

			resetURL := "https://adviserlabs.us.auth0.com/authorize?response_type=code&client_id=xBc5urnvhxSkh9Ajmj6Ge0tYU1c4xLYH&scope=openid%20profile%20email"

			log.Info("We will open a Login page on Auth0. Logging in from there will not do anything.")
			log.Info("There is a \"Don't remember your password?\" link to reset your forgotten password.")
			log.Info("Press Enter to open the password reset URL, which is:")
			log.Info(fmt.Sprintf("%s", resetURL))

			// Wait for user to press Enter
			fmt.Print("Press Enter to continue...")
			fmt.Scanln()

			var err error
			switch runtime.GOOS {
			case "linux":
				err = exec.Command("xdg-open", resetURL).Start()
			case "windows":
				err = exec.Command("rundll32", "url.dll,FileProtocolHandler", resetURL).Start()
			case "darwin":
				err = exec.Command("open", resetURL).Start()
			default:
				log.Error("Unsupported platform. Please manually open the URL in your browser.")
				return
			}

			if err != nil {
				log.Error(fmt.Sprintf("Failed to open browser page automatically. Please manually open: %s", resetURL))
			} else {
				log.Info("Password page opened in your default browser.")
			}
		},
	}

	return forgotCmd
}
