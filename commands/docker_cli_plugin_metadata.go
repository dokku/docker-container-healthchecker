package commands

import (
	"encoding/json"
	"fmt"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

// DockerCliPluginMetadataCommand is the command for the plugin metadata
type DockerCliPluginMetadataCommand struct {
	command.Meta
	// Version is the version of the plugin
	Version string
}

// PluginMetadata is the metadata for the plugin
type PluginMetadata struct {
	// SchemaVersion is the schema version of the plugin
	SchemaVersion string `json:"SchemaVersion"`
	// Vendor is the vendor of the plugin
	Vendor string `json:"Vendor"`
	// Version is the version of the plugin
	Version string `json:"Version"`
	// ShortDescription is the short description of the plugin
	ShortDescription string `json:"ShortDescription"`
}

func (c *DockerCliPluginMetadataCommand) Name() string {
	return "docker-cli-plugin-metadata"
}

func (c *DockerCliPluginMetadataCommand) Synopsis() string {
	return "Prints the metadata for the Docker CLI plugin"
}

func (c *DockerCliPluginMetadataCommand) Help() string {
	return command.CommandHelp(c)
}

// Hidden keeps the command out of the command list, since only the Docker
// CLI calls it
func (c *DockerCliPluginMetadataCommand) Hidden() bool {
	return true
}

func (c *DockerCliPluginMetadataCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Prints the metadata for the Docker CLI plugin",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *DockerCliPluginMetadataCommand) Arguments() []command.Argument {
	return []command.Argument{}
}

func (c *DockerCliPluginMetadataCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *DockerCliPluginMetadataCommand) FlagSet() *flag.FlagSet {
	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	return f
}

func (c *DockerCliPluginMetadataCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{},
	)
}

func (c *DockerCliPluginMetadataCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return c.run()
	})
}

func (c *DockerCliPluginMetadataCommand) run() error {
	metadata := PluginMetadata{
		SchemaVersion:    "0.1.0",
		Vendor:           "Jose Diaz-Gonzalez",
		Version:          c.Version,
		ShortDescription: "Runs healthchecks against local docker containers",
	}

	jsonData, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("Error marshaling metadata: %v", err)
	}

	fmt.Println(string(jsonData))

	return nil
}
