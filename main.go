package main

import (
	"context"
	"fmt"
	"os"

	"docker-container-healthchecker/commands"
	"docker-container-healthchecker/privsep"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/mitchellh/cli"
)

// The name of the cli tool
var AppName = "docker-container-healthchecker"

// Holds the version
var Version string

func main() {
	invokingUser, err := privsep.InvokingUser(os.Geteuid(), os.Getenv, privsep.LookupUser)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error executing CLI: %s\n", err.Error())
		os.Exit(1)
	}

	if invokingUser != nil && privsep.Supported() {
		os.Exit(privsep.Supervise(os.Args[1:], invokingUser))
	}

	os.Exit(Run(os.Args[1:]))
}

// Executes the specified subcommand
func Run(args []string) int {
	// When invoked by `docker <plugin-name> ...`, Docker CLI prepends the
	// plugin name as argv[1] and sets DOCKER_CLI_PLUGIN_ORIGINAL_CLI_COMMAND.
	// Strip the prepended name only in that case so direct invocations keep
	// their args intact.
	if os.Getenv("DOCKER_CLI_PLUGIN_ORIGINAL_CLI_COMMAND") != "" &&
		len(args) > 0 && args[0] == "healthcheck" {
		args = args[1:]
	}

	return command.Main(context.Background(), AppName, Version, args, Commands,
		command.WithUi(func(u cli.Ui) cli.Ui {
			return command.HumanZerologUiWithFields(u, make(map[string]interface{}, 0))
		}),
	)
}

// Returns a list of implemented commands
func Commands(ctx context.Context, meta command.Meta) map[string]cli.CommandFactory {
	return map[string]cli.CommandFactory{
		"add": func() (cli.Command, error) {
			return &commands.AddCommand{Meta: meta}, nil
		},
		"check": func() (cli.Command, error) {
			return &commands.CheckCommand{Meta: meta}, nil
		},
		"convert": func() (cli.Command, error) {
			return &commands.ConvertCommand{Meta: meta}, nil
		},
		"docker-cli-plugin-metadata": func() (cli.Command, error) {
			return &commands.DockerCliPluginMetadataCommand{Meta: meta, Version: Version}, nil
		},
		"exists": func() (cli.Command, error) {
			return &commands.ExistsCommand{Meta: meta}, nil
		},
		"version": func() (cli.Command, error) {
			return &command.VersionCommand{Meta: meta}, nil
		},
	}
}
