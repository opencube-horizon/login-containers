package main

import "flag"

type Arguments struct {
	ConfigFile          string
	ContainerConfigFile string
}

func parseArguments() Arguments {
	configFile := flag.String("config",
		"/etc/containerssh/authconfig_config.yaml",
		"Path to .yaml config file")

	containerConfigFile := flag.String("container-config",
		"/etc/containerssh/authconfig_container_config.yaml",
		"Path to .yaml config file for container")

	flag.Parse()

	return Arguments{ConfigFile: *configFile, ContainerConfigFile: *containerConfigFile}
}
