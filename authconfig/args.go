package main

import "flag"

type Arguments struct {
	ConfigFile string
}

func parseArguments() Arguments {
	configFile := flag.String("config",
		"",
		"Path to .yaml config file")

	flag.Parse()

	return Arguments{ConfigFile: *configFile}
}
