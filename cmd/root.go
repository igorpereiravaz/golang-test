package cmd

import (
	"os"

	"github.com/igorpereiravaz/golang-test/config"
	"github.com/igorpereiravaz/golang-test/pkg/logger"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "golang-test",
	Short: "A brief description of your application",
	Long:  `A longer description that spans multiple lines and likely contains`,
	Args:  cobra.MaximumNArgs(1),
}

func Execute() {
	defer func() {
		err := recover()
		if err != nil {
			logger.Logger.Fatalf("unexpected error while executing command: %v", err)
		}
	}()

	appCmdFallback := config.GetString("APP_CMD")
	if appCmdFallback != "" {
		os.Args = append(os.Args, appCmdFallback)
	}

	err := rootCmd.Execute()
	if err != nil {
		logger.Logger.WithError(err).Fatal("error while executing command")
	}

}
