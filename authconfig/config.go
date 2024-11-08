package main

import "go.containerssh.io/libcontainerssh/config"

type Config struct {
	config.HTTPServerConfiguration

	KanidmUrl          string `yaml:"kanidm_url"`
	KanidmIgnoreVerify bool   `yaml:"kanidm_ignore_verify"`
	KanidmBearerToken  string `yaml:"kanidm_bearer_token"`

	Registry        string `yaml:"registry"`
	BaseimagePrefix string `yaml:"baseimage_prefix"`
}
