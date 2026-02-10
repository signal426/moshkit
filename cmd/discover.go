package main

import "github.com/spf13/cobra"

func NewDiscoverCmd() *cobra.Command {
	return &cobra.Command{
		Use:  "discover",
		RunE: discover,
	}
}

func discover(cmd *cobra.Command, _ []string) error {
	return nil
}
