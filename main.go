/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package main

import (
    "github.com/eirhor/gcc-cli/features/cmd"
	"github.com/eirhor/gcc-cli/features/tenant"
)

func main() {
    cmd.AddCommand(tenant.Cmd)
    cmd.Execute()
}
