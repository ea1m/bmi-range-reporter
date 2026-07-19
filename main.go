package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("bmi", flag.ContinueOnError)
	flags.SetOutput(stderr)
	kg := flags.Float64("kg", 0, "weight in kilograms")
	cm := flags.Float64("cm", 0, "height in centimetres")
	lb := flags.Float64("lb", 0, "weight in pounds")
	inches := flags.Float64("in", 0, "height in inches")
	asJSON := flags.Bool("json", false, "emit JSON")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: bmi --kg 70 --cm 175")
		fmt.Fprintln(stderr, "       bmi --lb 154 --in 69")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected arguments: %v\n", flags.Args())
		return 2
	}

	metric := *kg != 0 || *cm != 0
	imperial := *lb != 0 || *inches != 0
	if metric && imperial {
		fmt.Fprintln(stderr, "mix metric and imperial flags is not supported")
		return 2
	}

	var result Result
	var err error
	switch {
	case metric:
		if *kg == 0 || *cm == 0 {
			fmt.Fprintln(stderr, "both --kg and --cm are required")
			return 2
		}
		result, err = ComputeMetric(*kg, *cm)
	case imperial:
		if *lb == 0 || *inches == 0 {
			fmt.Fprintln(stderr, "both --lb and --in are required")
			return 2
		}
		result, err = ComputeImperial(*lb, *inches)
	default:
		flags.Usage()
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "bmi: %v\n", err)
		return 2
	}

	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(result); err != nil {
			fmt.Fprintf(stderr, "bmi: %v\n", err)
			return 1
		}
		return 0
	}

	fmt.Fprintf(stdout, "BMI: %.1f\n", result.BMI)
	fmt.Fprintf(stdout, "Category: %s\n", result.Category)
	return 0
}
