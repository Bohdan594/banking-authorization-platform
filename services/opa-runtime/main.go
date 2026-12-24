package main

import (
	"os"

	"github.com/open-policy-agent/opa/cmd"
	"github.com/open-policy-agent/opa/v1/runtime"
)

func main() {
	runtime.RegisterPlugin("banking_groups", factory{})
	//реєструємо фабрику
	err := cmd.RootCommand.Execute()
	if err != nil {
		os.Exit(1)
	}
}
