// ContainerSSH Authentication and Configuration Server
//
// This OpenAPI document describes the API endpoints that are required for implementing an authentication
// and configuration server for ContainerSSH. (See https://github.com/containerssh/containerssh for details.)
//
//	Schemes: http, https
//	Host: localhost
//	BasePath: /
//	Version: 0.5.0
//
//	Consumes:
//	- application/json
//
//	Produces:
//	- application/json
//
// swagger:meta
package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"strconv"

	"go.containerssh.io/containerssh/auth"
	authWebhook "go.containerssh.io/containerssh/auth/webhook"
	"go.containerssh.io/containerssh/config"
	configWebhook "go.containerssh.io/containerssh/config/webhook"
	"go.containerssh.io/containerssh/http"
	"go.containerssh.io/containerssh/log"
	"go.containerssh.io/containerssh/metadata"
	"go.containerssh.io/containerssh/service"
	"gopkg.in/yaml.v3"
	v1 "k8s.io/api/core/v1"
	"k8s.io/utils/pointer"

	// "k8s.io/apimachinery/pkg/api/resource"
	// "k8s.io/utils/pointer"
	goHttp "net/http"
	"os"
	"os/signal"
	"syscall"
)

//var etcdClient clientv3.Client

var (
	version   string
	buildTime string
)

type authHandler struct {
	config Config
}

type configHandler struct {
	config          Config
	containerConfig config.KubernetesPodConfig
}

type handler struct {
	authHandler   goHttp.Handler
	configHandler goHttp.Handler
}

func (a *authHandler) OnAuthorization(meta metadata.ConnectionAuthenticatedMetadata) (
	bool,
	metadata.ConnectionAuthenticatedMetadata,
	error,
) {
	fmt.Printf("Authorization: %+v\n", meta)
	return true, meta.Authenticated(meta.Username), nil
}

func (a *authHandler) OnPassword(metadata metadata.ConnectionAuthPendingMetadata, password []byte) (
	bool,
	metadata.ConnectionAuthenticatedMetadata,
	error,
) {
	fmt.Printf("[Password] Authenticating %s (%s)\n", metadata.Username, metadata.ConnectionID)
	tr := &goHttp.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: (*a).config.KanidmIgnoreVerify},
	}
	client := &goHttp.Client{Transport: tr}

	authenticator := Authenticator{Client: client, Url: (*a).config.KanidmUrl}
	response := authenticator.Authenticate(metadata.Username, password)
	if response == nil {
		fmt.Printf("[Password] Authenticated: %s\n", metadata.Username)
		return true, metadata.Authenticated(metadata.Username), nil
	}

	return false, metadata.AuthFailed(), response
}

func (a *authHandler) OnPubKey(meta metadata.ConnectionAuthPendingMetadata, publicKey auth.PublicKey) (
	bool,
	metadata.ConnectionAuthenticatedMetadata,
	error,
) {
	fmt.Printf("[Pubkey] Authenticating %s (%s)\n", meta.Username, meta.ConnectionID)
	tr := &goHttp.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: (*a).config.KanidmIgnoreVerify},
	}
	client := &goHttp.Client{Transport: tr}

	authenticator := Authenticator{Client: client, Url: (*a).config.KanidmUrl}
	response := authenticator.CheckPubkey(meta.Username, publicKey)
	if response == nil {
		fmt.Printf("[Pubkey] Authenticated: %s\n", meta.Username)
		return true, meta.Authenticated(meta.Username), nil
	}

	return false, meta.AuthFailed(), response
}

func artifactExists(registry string, project string, repository string) (bool, error) {
	url := fmt.Sprintf("https://%s/api/v2.0/projects/%s/repositories/%s/artifacts",
		registry, project, repository)
	res, err := goHttp.Get(url)
	defer res.Body.Close()
	if err != nil {
		return false, err
	}

	count, err := strconv.ParseInt(res.Header.Get("X-Total-Count"), 10, 32)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (c *configHandler) OnConfig(request config.Request) (config.AppConfig, error) {
	cfg := config.AppConfig{}

	tr := &goHttp.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: (*c).config.KanidmIgnoreVerify},
	}
	client := &goHttp.Client{Transport: tr}
	authenticator := Authenticator{Client: client, Url: (*c).config.KanidmUrl}
	uid, err := authenticator.GetGID(request.Username)
	if err != nil {
		return cfg, err
	}
	pod := (*c).containerConfig

	exists, err := artifactExists((*c).config.Registry, (*c).config.Project,
		fmt.Sprintf("%s-%s", (*c).config.BaseimagePrefix, request.Username))
	if err != nil {
		return cfg, err
	}
	var image string
	if exists {
		image = fmt.Sprintf("%s/%s/%s-%s:latest",
			(*c).config.Registry, (*c).config.Project, (*c).config.BaseimagePrefix, request.Username)
	} else {
		image = fmt.Sprintf("%s/%s/%s:latest",
			(*c).config.Registry, (*c).config.Project, (*c).config.Baseimage)
	}
	pod.Spec.Containers[0].Image = image
	pod.Spec.Containers[0].Env = []v1.EnvVar{
		{Name: "CONTAINERSSH_CONNECTIONID", Value: request.ConnectionID},
		{Name: "HOME", Value: fmt.Sprintf("/home/%s", request.Username)},
	}
	pod.Metadata.Namespace = fmt.Sprintf("ns-%s", request.Username)
	seccompProfile := v1.SeccompProfile{
		Type:             "Localhost",
		LocalhostProfile: pointer.String("profiles/opencube.json"),
	}
	securityContext := v1.PodSecurityContext{
		RunAsUser:  pointer.Int64(int64(uid)),
		RunAsGroup: pointer.Int64(int64(uid)),
		FSGroup:    pointer.Int64(int64(uid)),
	}
	pod.Spec.SecurityContext = &securityContext

	securityContextContainer := v1.SecurityContext{
		SeccompProfile: &seccompProfile,
	}
	pod.Spec.Containers[0].SecurityContext = &securityContextContainer
	pod.Metadata.GenerateName = fmt.Sprintf("containerssh-%s-", request.Username)
	pod.Spec.Containers[0].WorkingDir = fmt.Sprintf("/home/%s", request.Username)
	volumeMount := v1.VolumeMount{
		Name:      "containerssh-volume",
		MountPath: fmt.Sprintf("/home/%s", request.Username),
	}
	pod.Spec.Containers[0].VolumeMounts = []v1.VolumeMount{volumeMount}

	vol := v1.Volume{
		Name: "containerssh-volume",
		VolumeSource: v1.VolumeSource{
			PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{ClaimName: "pvc-home-directory"}}}
	pod.Spec.Volumes = []v1.Volume{vol}
	pod.Spec.ServiceAccountName = "containerssh"
	pod.Spec.AutomountServiceAccountToken = pointer.Bool(true)

	cfg.Kubernetes.Pod = pod

	return cfg, nil
}

func (h *handler) ServeHTTP(writer goHttp.ResponseWriter, request *goHttp.Request) {
	switch request.URL.Path {
	case "/password":
		fallthrough
	case "/pubkey":
		h.authHandler.ServeHTTP(writer, request)
	case "/config":
		h.configHandler.ServeHTTP(writer, request)
	default:
		writer.WriteHeader(404)
	}
}

func main() {
	fmt.Printf("Starting Authconfig server Version %s, build time %s\n", version, buildTime)
	logger, err := log.NewLogger(
		config.LogConfig{
			Level:       config.LogLevelDebug,
			Format:      config.LogFormatLJSON,
			Destination: config.LogDestinationStdout,
		},
	)
	if err != nil {
		panic(err)
	}
	configHandler := configHandler{}
	authHandler := authHandler{}

	arguments := parseArguments()
	if arguments.ConfigFile == "" {
		logger.Error("Did not provide a valid config file!")
		os.Exit(-1)
	}
	if arguments.ContainerConfigFile == "" {
		logger.Error("Did not provide a valid container config file!")
		os.Exit(-1)
	}

	configFile, err := os.ReadFile(arguments.ConfigFile)
	if err != nil {
		logger.Error(fmt.Sprintf("Error while reading config file: %s\n", err))
		os.Exit(-1)
	}
	err = yaml.Unmarshal(configFile, &authHandler.config)
	if err != nil {
		logger.Error(fmt.Sprintf("Error while parsing config file: %s\n", err))
		os.Exit(-1)
	}

	configHandler.config = authHandler.config

	containerConfigFile, err := os.ReadFile(arguments.ContainerConfigFile)
	if err != nil {
		logger.Error(fmt.Sprintf("Error while reading container config file: %s\n", err))
		os.Exit(-1)
	}
	err = yaml.Unmarshal(containerConfigFile, &configHandler.containerConfig)
	if err != nil {
		logger.Error(fmt.Sprintf("Error while parsing container config file: %s\n", err))
		os.Exit(-1)
	}

	authHTTPHandler := authWebhook.NewHandler(&authHandler, logger)
	configHTTPHandler, err := configWebhook.NewHandler(&configHandler, logger)
	if err != nil {
		panic(err)
	}

	var httpConfig config.HTTPServerConfiguration
	err = yaml.Unmarshal(configFile, &httpConfig)
	if err != nil {
		panic(err)
	}

	srv, err := http.NewServer(
		"authconfig",
		httpConfig,
		&handler{
			authHandler:   authHTTPHandler,
			configHandler: configHTTPHandler,
		},
		logger,
		func(s string) {

		},
	)
	if err != nil {
		panic(err)
	}

	running := make(chan struct{})
	stopped := make(chan struct{})
	lifecycle := service.NewLifecycle(srv)
	lifecycle.OnRunning(
		func(s service.Service, l service.Lifecycle) {
			println("Auth-Config Server is now running...")
			close(running)
		},
	).OnStopped(
		func(s service.Service, l service.Lifecycle) {
			close(stopped)
		},
	)
	exitSignalList := []os.Signal{os.Interrupt, os.Kill, syscall.SIGINT, syscall.SIGTERM}
	exitSignals := make(chan os.Signal, 1)
	signal.Notify(exitSignals, exitSignalList...)
	go func() {
		if err := lifecycle.Run(); err != nil {
			panic(err)
		}
	}()
	select {
	case <-running:
		if _, ok := <-exitSignals; ok {
			println("Stopping Auth-Config Server...")
			lifecycle.Stop(context.Background())
		}
	case <-stopped:
	}
}
