package cmd

import (
	"github.com/igorpereiravaz/golang-test/internal/httpserver/gin"
	"github.com/spf13/cobra"
)

var (
	httpCommand = &cobra.Command{
		Use:   "http",
		Short: "initializes the codebase running as http server",
		Long:  "initializes the codebase running as http server",
		RunE:  httpExecute,
	}
)

func init() {
	rootCmd.AddCommand(httpCommand)
}

func httpExecute(cmd *cobra.Command, args []string) error {

	s := gin.New()

	err := s.Start(cmd.Context())
	if err != nil {
		return err
	}

	return nil
}
