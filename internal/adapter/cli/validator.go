package cli

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"time"
)

type commandID int

const (
	cmdFetch commandID = iota
	cmdAdd
	cmdSetInterval
	cmdSetWorkers
	cmdList
	cmdDelete
	cmdArticles
)

// validateCommand checks user input by enum for existing commands
func validateCommand(command string) (commandID, *flag.FlagSet, error) {
	commands := []*flag.FlagSet{
		flag.NewFlagSet("fetch", flag.ExitOnError),
		flag.NewFlagSet("add", flag.ExitOnError),
		flag.NewFlagSet("set-interval", flag.ExitOnError),
		flag.NewFlagSet("set-workers", flag.ExitOnError),
		flag.NewFlagSet("list", flag.ExitOnError),
		flag.NewFlagSet("delete", flag.ExitOnError),
		flag.NewFlagSet("articles", flag.ExitOnError),
	}

	var cmdIdx commandID = -1
	var fs *flag.FlagSet
	for i := range commands {
		if commands[i].Name() == command {
			cmdIdx = commandID(i)
			fs = commands[i]
			break
		}
	}
	if cmdIdx == -1 {
		return 0, nil, fmt.Errorf("unknown command: %s", command)
	}

	return cmdIdx, fs, nil
}

const (
	minNumWorkers = 1
	maxNumWorkers = 100

	minTimerInterval = "1s"
	maxTimerInterval = "10h"

	urlSocket = "/tmp/rss.sock"
)

var (
	errIntervalCfg     = errors.New("Interval config has invalid time format")
	errIntervalSameVal = errors.New("Interval is not changed from previous value")
	errWorkersNumCfg   = errors.New("WorkersNum config has invalid value")
	errWorkersSameVal  = errors.New("Number of workers are not changed from previous value")
	errWriterSocket    = errors.New("rss is not fetching or socket doesn't listening")
	errCannotParse     = errors.New("cannot parse arguments")
)

func (cli *CliHandler) validateSetInterval() (time.Duration, error) {
	if len(cli.args) < 1 {
		return 0, errors.New("Duration is required")
	}

	newVal, err := time.ParseDuration(cli.args[0])
	if err != nil {
		// Dev message
		cli.writer.WriteError("Interval has invalid time format", "arg", cli.args[0])
		// User message
		return 0, fmt.Errorf("Interval has invalid time format: %s", cli.args[0])
	}

	minVal, err := time.ParseDuration(minTimerInterval)
	if err != nil {
		// Dev message
		cli.writer.WriteError("Interval has invalid config time format", "op", "validateSetInterval", "error", err, "min-interval", minTimerInterval)

		// User message
		return 0, errIntervalCfg
	}
	maxVal, err := time.ParseDuration(maxTimerInterval)
	if err != nil {
		// Dev message
		cli.writer.WriteError("Interval has invalid config time format", "op", "validateSetInterval", "error", err, "max-interval", maxTimerInterval)
		// User message
		return 0, errIntervalCfg
	}

	if newVal < minVal || newVal > maxVal {
		// Dev message
		cli.writer.WriteError("Interval is out of possible range",
			"op", "validateSetInterval",
			"minVal", minVal,
			"maxVal", maxVal,
		)
		// User message
		return 0, fmt.Errorf("Interval is out of possible range [%v, %v]: %v\n", minVal, maxVal, newVal)
	} else if oldVal := cli.aggrService.GetInterval(); oldVal == newVal {
		// Dev message
		cli.writer.WriteError("Interval is not changed from previous value",
			"op", "validateSetInterval",
			"prevTimerInterval", oldVal,
			"currTimerInterval", newVal,
		)
		// User message
		return 0, errIntervalSameVal

	}

	return newVal, nil
}

func (cli *CliHandler) validateSetWorkers() (int32, error) {
	if len(cli.args) < 1 {
		cli.writer.WriteError("Number of workers is required",
			"op", "validateSetWorkers",
			"args", cli.args,
		)
		return 0, fmt.Errorf("number of workers is required")
	}

	newVal, err := strconv.Atoi(cli.args[0])
	if err != nil {
		// Dev message
		cli.writer.WriteError("Number of workers config defined incorrectly",
			"op", "validateSetWorkers",
			"error", err,
		)
		// User message
		return 0, fmt.Errorf("Invalid input, it must be integer in range.")
	}

	if minNumWorkers < 1 || maxNumWorkers < 1 || maxNumWorkers <= minNumWorkers {
		// Dev message
		cli.writer.WriteError("Number of workers config defined incorrectly",
			"op", "validateSetWorkers",
			"minNumWorkers", minNumWorkers,
			"maxNumWorkers", maxNumWorkers,
		)
		// User message
		return 0, errors.New("Number of workers config defined incorrectly")
	}

	if newVal < minNumWorkers || newVal > maxNumWorkers {
		// Dev message
		cli.writer.WriteError("Number of workers is out of possible range",
			"op", "validateSetWorkers",
			"minNumWorkers", minNumWorkers,
			"maxNumWorkers", maxNumWorkers,
		)
		// User message
		return 0, fmt.Errorf("Number of workers is out of possible range [%d, %d]: %d\n", minNumWorkers, maxNumWorkers, newVal)
	} else if oldVal := int(cli.aggrService.GetWorkers()); oldVal == newVal {
		// Dev message
		cli.writer.WriteError("Number of workers are not changed from previous value",
			"op", "validateSetWorkers",
			"prevNumWorkers", oldVal,
			"currNumWorkers", newVal,
		)
		// User message
		return 0, errWorkersSameVal
	}

	return int32(newVal), nil
}

func (cli *CliHandler) validateAdd() (string, string, error) {
	name := cli.fs.String("name", "", "Feed name")
	url := cli.fs.String("url", "", "RSS feed URL to add")

	if err := cli.fs.Parse(cli.args); err != nil {
		// Dev message
		cli.writer.WriteError("cannot parse 'add' arguments", "op", "validateAdd", "error", err, "args", cli.args)
		// User message
		return "", "", errCannotParse
	}

	if *name == "" || *url == "" {
		// Dev message
		cli.writer.WriteError("both name and url are required", "op", "validateAdd", "name", *name, "url", *url)
		// User message
		return "", "", fmt.Errorf("both name:[%s] and url:[%s] are required", *name, *url)
	}
	return *name, *url, nil
}

func (cli *CliHandler) validateList() (int, error) {
	nStr := cli.fs.String("num", "0", "Number of feeds to show")
	if err := cli.fs.Parse(cli.args); err != nil {
		// Dev message
		cli.writer.WriteError("cannot parse 'list' arguments", "op", "validateList", "error", err, "args", cli.args)
		// User message
		return 0, errCannotParse
	}
	n, err := strconv.Atoi(*nStr)
	if err != nil {
		// Dev message
		cli.writer.WriteError("cannot parse 'list' arguments", "op", "validateList", "error", err, "args", cli.args)
		// User message
		return 0, fmt.Errorf("Invalid non-digit argument provided: %s", *nStr)
	}
	return n, nil
}

func (cli *CliHandler) validateDelete() (string, error) {
	name := cli.fs.String("name", "", "Feed name")
	if err := cli.fs.Parse(cli.args); err != nil {
		// Dev message
		cli.writer.WriteError("cannot parse 'delete' arguments", "op", "validateDelete", "error", err, "args", cli.args)
		// User message
		return "", errCannotParse
	}

	if *name == "" {
		// Dev message
		cli.writer.WriteError("name is required", "op", "validateDelete", "name", *name)
		// User message
		return "", fmt.Errorf("name of feed is required")
	}

	return *name, nil
}
