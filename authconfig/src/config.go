package main

import "go.containerssh.io/containerssh/config"

type Config struct {
	config.HTTPServerConfiguration

	KanidmUrl          string `yaml:"kanidm_url"`
	KanidmIgnoreVerify bool   `yaml:"kanidm_ignore_verify"`
	KanidmBearerToken  string `yaml:"kanidm_bearer_token"`

	Registry        string `yaml:"registry"`
	Project         string `yaml:"project"`
	BaseimagePrefix string `yaml:"baseimage_prefix"`
	Baseimage       string `yaml:"baseimage"`
}
