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
	errIntervalCfg     = errors.New("interval config has invalid time format")
	errIntervalSameVal = errors.New("interval is not changed from previous value")
	errWorkersSameVal  = errors.New("number of workers are not changed from previous value")
	errWriterSocket    = errors.New("rss is not fetching or socket doesn't listening")
	errCannotParse     = errors.New("cannot parse arguments")
)

func (cli *CliHandler) validateSetInterval() (time.Duration, error) {
	if len(cli.args) < 1 {
		return 0, errors.New("duration is required")
	}

	newVal, err := time.ParseDuration(cli.args[0])
	if err != nil {
		// User message
		return 0, fmt.Errorf("interval has invalid time format: %s", cli.args[0])
	}

	minVal, err := time.ParseDuration(minTimerInterval)
	if err != nil {
		// User message
		return 0, errIntervalCfg
	}
	maxVal, err := time.ParseDuration(maxTimerInterval)
	if err != nil {
		// User message
		return 0, errIntervalCfg
	}

	if newVal < minVal || newVal > maxVal {
		// User message
		return 0, fmt.Errorf("interval is out of possible range [%v, %v]: %v", minVal, maxVal, newVal)
	} else if oldVal := cli.aggrService.GetInterval(); oldVal == newVal {
		// User message
		return 0, errIntervalSameVal
	}

	return newVal, nil
}

func (cli *CliHandler) validateSetWorkers() (int32, error) {
	if len(cli.args) < 1 {
		return 0, fmt.Errorf("number of workers is required")
	}

	newVal, err := strconv.Atoi(cli.args[0])
	if err != nil {
		// User message
		return 0, fmt.Errorf("invalid input, it must be integer in range")
	}

	if minNumWorkers < 1 || maxNumWorkers < 1 || maxNumWorkers <= minNumWorkers {
		// User message
		return 0, errors.New("number of workers config defined incorrectly")
	}

	if newVal < minNumWorkers || newVal > maxNumWorkers {
		// User message
		return 0, fmt.Errorf("number of workers is out of possible range [%d, %d]: %d", minNumWorkers, maxNumWorkers, newVal)
	} else if oldVal := int(cli.aggrService.GetWorkers()); oldVal == newVal {
		// User message
		return 0, errWorkersSameVal
	}

	return int32(newVal), nil
}

func (cli *CliHandler) validateAdd() (string, string, error) {
	name := cli.fs.String("name", "", "Feed name")
	url := cli.fs.String("url", "", "RSS feed URL to add")

	if err := cli.fs.Parse(cli.args); err != nil {
		// User message
		return "", "", errCannotParse
	}

	if *name == "" || *url == "" {
		// User message
		return "", "", fmt.Errorf("both name:[%s] and url:[%s] are required", *name, *url)
	}
	return *name, *url, nil
}

func (cli *CliHandler) validateList() (int, error) {
	nStr := cli.fs.String("num", "0", "Number of feeds to show")
	if err := cli.fs.Parse(cli.args); err != nil {
		// User message
		return 0, errCannotParse
	}
	n, err := strconv.Atoi(*nStr)
	if err != nil {
		// User message
		return 0, fmt.Errorf("invalid non-digit argument provided: %s", *nStr)
	}
	return n, nil
}

func (cli *CliHandler) validateDelete() (string, error) {
	name := cli.fs.String("name", "", "Feed name")
	if err := cli.fs.Parse(cli.args); err != nil {
		// User message
		return "", errCannotParse
	}

	if *name == "" {
		// User message
		return "", fmt.Errorf("name of feed is required")
	}

	return *name, nil
}

func (cli *CliHandler) validateArticles() (string, int, error) {
	name := cli.fs.String("name", "", "Feed name")
	num := cli.fs.Int("num", 3, "number of articles")
	
	if err := cli.fs.Parse(cli.args); err != nil {
		return "", 0, errCannotParse
	}

	if *name == "" {
		return "", 0, fmt.Errorf("name of feed is required")
	}

	if *num <= 0 {
		return "", 0, fmt.Errorf("number cannot be equal or less than 0")

	}

	return *name, *num,  nil
}