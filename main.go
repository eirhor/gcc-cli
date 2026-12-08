/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"github.com/eirhor/gcc-cli/features/cmd"
	"github.com/eirhor/gcc-cli/features/culture"
	"github.com/eirhor/gcc-cli/features/environment"
	"github.com/eirhor/gcc-cli/features/localization"
	"github.com/eirhor/gcc-cli/features/tenant"
)

func main() {
	cmd.AddCommand(culture.Cmd)
	cmd.AddCommand(localization.Cmd)
	cmd.AddCommand(environment.Cmd)
	cmd.AddCommand(tenant.Cmd)
	cmd.Execute()
}
