/*
Copyright © 2025 Aji Hamdani Ahmad <ajihamdani@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "crafter",
	Short: "Crafter is a tool to generate command line applications",
	Long:  "Crafter help you create command line applications, make your life easier",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
