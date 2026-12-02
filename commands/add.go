package commands

import (
	"docker-container-healthchecker/appjson"
	"fmt"
	"os"

	"github.com/Jeffail/gabs/v2"
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type AddCommand struct {
	command.Meta

	appJSONFile    string
	checkType      string
	ifEmpty        bool
	inPlace        bool
	listeningCheck bool
	name           string
	prettyPrint    bool
	port           int
	uptime         int
	warn           bool
}

func (c *AddCommand) Name() string {
	return "add"
}

func (c *AddCommand) Synopsis() string {
	return "Adds a healthcheck to a process type"
}

func (c *AddCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *AddCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Add the default uptime healthcheck to the web process type",
			Command:     fmt.Sprintf("%s %s web", c.AppName(), c.Name()),
		},
		{
			Description: "Add the default listening healthcheck to the web process type",
			Command:     fmt.Sprintf("%s %s web --listening-check", c.AppName(), c.Name()),
		},
		{
			Description: "Add the default uptime healthcheck to the web process type if there are no web healthchecks",
			Command:     fmt.Sprintf("%s %s web --if-empty", c.AppName(), c.Name()),
		},
	}
}

func (c *AddCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	args = append(args, command.Argument{
		Name:        "process-type",
		Description: "process type to add a check to",
		Optional:    true,
		Type:        command.ArgumentString,
	})
	return args
}

func (c *AddCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *AddCommand) FlagSet() *flag.FlagSet {
	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	f.BoolVar(&c.prettyPrint, "pretty", false, "pretty print json output")
	f.BoolVar(&c.ifEmpty, "if-empty", false, "only add if there are no healthchecks for the process")
	f.BoolVar(&c.inPlace, "in-place", false, "modify any app.json file in place")
	f.StringVar(&c.appJSONFile, "app-json", "app.json", "full path to app.json file to update")
	f.StringVar(&c.name, "name", "", "name to use for added check")
	f.StringVar(&c.checkType, "type", "startup", "check to interpret")
	f.BoolVar(&c.listeningCheck, "listening-check", false, "use a listening instead of uptime check")
	f.BoolVar(&c.warn, "warn-only", false, "only warn on error")
	f.IntVar(&c.port, "port", 5000, "container port to use")
	f.IntVar(&c.uptime, "uptime", 1, "amount of time the container should be running for at minimum")
	return f
}

func (c *AddCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{
			"--app-json":  complete.PredictAnything,
			"--if-empty":  complete.PredictNothing,
			"--in-place":  complete.PredictNothing,
			"--name":      complete.PredictAnything,
			"--port":      complete.PredictAnything,
			"--pretty":    complete.PredictNothing,
			"--type":      complete.PredictSet("liveness", "readiness", "startup"),
			"--uptime":    complete.PredictAnything,
			"--warn-only": complete.PredictNothing,
		},
	)
}

func (c *AddCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return c.run(arguments)
	})
}

func (c *AddCommand) run(arguments map[string]command.Argument) error {
	contents := []byte("{}")
	if c.appJSONFile != "" {
		if _, err := os.Stat(c.appJSONFile); err == nil {
			contents, err = os.ReadFile(c.appJSONFile)
			if err != nil {
				c.Ui.Warn(err.Error())
				contents = []byte("{}")
			}
		}
	}

	parsed, err := gabs.ParseJSON(contents)
	if err != nil {
		return err
	}

	processType := arguments["process-type"].StringValue()
	if processType == "" {
		processType = "web"
	}
	path := fmt.Sprintf("healthchecks.%s", processType)
	exists := parsed.ExistsP(path)
	length := len(parsed.Path(path).Children())
	if c.ifEmpty && exists && length > 0 {
		return c.writeAppJSON(parsed)
	}

	healthcheck := appjson.Healthcheck{
		Name: "default",
		Type: c.checkType,
		Warn: c.warn,
	}

	if c.name != "" {
		healthcheck.Name = c.name
	}

	if c.listeningCheck {
		healthcheck.Listening = true
		healthcheck.Port = c.port
	} else {
		healthcheck.Uptime = c.uptime
	}

	if exists && length > 0 {
		parsed.ArrayAppend(healthcheck, "healthchecks", processType)
	} else {
		parsed.SetP([]appjson.Healthcheck{healthcheck}, path)
	}

	return c.writeAppJSON(parsed)
}

func (c *AddCommand) writeAppJSON(container *gabs.Container) error {
	var b []byte
	if c.prettyPrint {
		b = container.BytesIndent("", "  ")
	} else {
		b = container.Bytes()
	}

	if c.inPlace {
		return os.WriteFile(c.appJSONFile, b, 0644)
	}

	fmt.Println(string(b))
	return nil
}
