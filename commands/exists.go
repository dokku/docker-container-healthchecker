package commands

import (
	"fmt"
	"os"

	"github.com/Jeffail/gabs/v2"
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type ExistsCommand struct {
	command.Meta

	appJSONFile string
}

func (c *ExistsCommand) Name() string {
	return "exists"
}

func (c *ExistsCommand) Synopsis() string {
	return "Checks if a process type has any healthchecks defined"
}

func (c *ExistsCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ExistsCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Check if there are any web healthchecks",
			Command:     fmt.Sprintf("%s %s web", c.AppName(), c.Name()),
		},
	}
}

func (c *ExistsCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	args = append(args, command.Argument{
		Name:        "process-type",
		Description: "process type to add a check to",
		Optional:    false,
		Type:        command.ArgumentString,
	})
	return args
}

func (c *ExistsCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ExistsCommand) FlagSet() *flag.FlagSet {
	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	f.StringVar(&c.appJSONFile, "app-json", "app.json", "full path to app.json file")
	return f
}

func (c *ExistsCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{
			"--app-json": complete.PredictAnything,
		},
	)
}

func (c *ExistsCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return c.run(arguments)
	})
}

func (c *ExistsCommand) run(arguments map[string]command.Argument) error {
	contents := []byte("{}")
	if c.appJSONFile != "" {
		if _, err := os.Stat(c.appJSONFile); err == nil {
			contents, err = os.ReadFile(c.appJSONFile)
			if err != nil {
				return err
			}
		}
	}

	parsed, err := gabs.ParseJSON(contents)
	if err != nil {
		return err
	}

	processType := arguments["process-type"].StringValue()
	path := fmt.Sprintf("healthchecks.%s", processType)
	exists := parsed.ExistsP(path)
	length := len(parsed.Path(path).Children())
	if exists && length > 0 {
		return nil
	}

	return fmt.Errorf("No healthchecks found in app.json for %s process type", processType)
}
