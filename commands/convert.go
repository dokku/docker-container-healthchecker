package commands

import (
	"docker-container-healthchecker/convert"
	"fmt"
	"os"

	"github.com/Jeffail/gabs/v2"
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type ConvertCommand struct {
	command.Meta

	appJSONFile string
	inPlace     bool
	prettyPrint bool
}

func (c *ConvertCommand) Name() string {
	return "convert"
}

func (c *ConvertCommand) Synopsis() string {
	return "Converts a CHECKS file into app.json format"
}

func (c *ConvertCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ConvertCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Convert a file",
			Command:     fmt.Sprintf("%s %s CHECKS", c.AppName(), c.Name()),
		},
	}
}

func (c *ConvertCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	args = append(args, command.Argument{
		Name:        "check-file",
		Description: "path to check file",
		Optional:    false,
		Type:        command.ArgumentString,
	})
	return args
}

func (c *ConvertCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ConvertCommand) FlagSet() *flag.FlagSet {
	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	f.BoolVar(&c.inPlace, "in-place", false, "modify any app.json file in place")
	f.BoolVar(&c.prettyPrint, "pretty", false, "pretty print json output")
	f.StringVar(&c.appJSONFile, "app-json", "", "full path to app.json file")
	return f
}

func (c *ConvertCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{
			"--app-json": complete.PredictAnything,
			"--in-place": complete.PredictNothing,
			"--pretty":   complete.PredictNothing,
		},
	)
}

func (c *ConvertCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return c.run(arguments)
	})
}

func (c *ConvertCommand) run(arguments map[string]command.Argument) error {
	data, err := os.ReadFile(arguments["check-file"].StringValue())
	if err != nil {
		return err
	}

	checkFile := convert.New(convert.WithData(data))
	if err := checkFile.Parse(); err != nil {
		return err
	}

	contents := []byte("{}")
	if c.appJSONFile != "" {
		if _, err := os.Stat(c.appJSONFile); err != nil {
			return err
		}

		contents, err = os.ReadFile(c.appJSONFile)
		if err != nil {
			return err
		}
	}

	parsed, err := gabs.ParseJSON(contents)
	if err != nil {
		return err
	}

	parsed.SetP(checkFile.ToHealthchecks(), "healthchecks.web")

	var b []byte
	if c.prettyPrint {
		b = parsed.BytesIndent("", "  ")
	} else {
		b = parsed.Bytes()
	}

	if c.inPlace {
		return os.WriteFile(c.appJSONFile, b, 0644)
	}

	fmt.Println(string(b))

	return nil
}
