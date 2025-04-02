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
	"go.containerssh.io/libcontainerssh/auth"
	authWebhook "go.containerssh.io/libcontainerssh/auth/webhook"
	"go.containerssh.io/libcontainerssh/config"
	configWebhook "go.containerssh.io/libcontainerssh/config/webhook"
	"go.containerssh.io/libcontainerssh/http"
	"go.containerssh.io/libcontainerssh/log"
	"go.containerssh.io/libcontainerssh/metadata"
	"go.containerssh.io/libcontainerssh/service"
	"gopkg.in/yaml.v3"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	goHttp "net/http"
	"os"
	"os/signal"
	"syscall"
)

//var etcdClient clientv3.Client

var appConfig Config

type authHandler struct {
}

// swagger:operation POST /authz Authentication authPassword
//
// # Password authentication
//
// ---
// parameters:
//   - name: request
//     in: body
//     description: The authentication request
//     required: true
//     schema:
//     "$ref": "#/definitions/PasswordAuthRequest"
//
// responses:
//
//	"200":
//	  "$ref": "#/responses/AuthResponse"
func (a *authHandler) OnAuthorization(meta metadata.ConnectionAuthenticatedMetadata) (
	bool,
	metadata.ConnectionAuthenticatedMetadata,
	error,
) {
	fmt.Printf("Authorization: %+v\n", meta)
	return true, meta.Authenticated(meta.Username), nil
}

// swagger:operation POST /password Authentication authPassword
//
// # Password authentication
//
// ---
// parameters:
//   - name: request
//     in: body
//     description: The authentication request
//     required: true
//     schema:
//     "$ref": "#/definitions/PasswordAuthRequest"
//
// responses:
//
//	"200":
//	  "$ref": "#/responses/AuthResponse"
func (a *authHandler) OnPassword(metadata metadata.ConnectionAuthPendingMetadata, password []byte) (
	bool,
	metadata.ConnectionAuthenticatedMetadata,
	error,
) {
	fmt.Printf("[Password] Authenticating %s (%s)\n", metadata.Username, metadata.ConnectionID)
	tr := &goHttp.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: appConfig.KanidmIgnoreVerify},
	}
	client := &goHttp.Client{Transport: tr}

	authenticator := Authenticator{Client: client, Url: appConfig.KanidmUrl}
	response := authenticator.Authenticate(metadata.Username, password)
	if response == nil {
		fmt.Printf("[Password] Authenticated: %s\n", metadata.Username)
		return true, metadata.Authenticated(metadata.Username), nil
	}

	return false, metadata.AuthFailed(), response
}

// swagger:operation POST /pubkey Authentication authPubKey
//
// # Public key authentication
//
// ---
// parameters:
//   - name: request
//     in: body
//     description: The authentication request
//     required: true
//     schema:
//     "$ref": "#/definitions/PublicKeyAuthRequest"
//
// responses:
//
//	"200":
//	  "$ref": "#/responses/AuthResponse"
func (a *authHandler) OnPubKey(meta metadata.ConnectionAuthPendingMetadata, publicKey auth.PublicKey) (
	bool,
	metadata.ConnectionAuthenticatedMetadata,
	error,
) {
	fmt.Printf("[Pubkey] Authenticating %s (%s)\n", meta.Username, meta.ConnectionID)
	tr := &goHttp.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: appConfig.KanidmIgnoreVerify},
	}
	client := &goHttp.Client{Transport: tr}

	authenticator := Authenticator{Client: client, Url: appConfig.KanidmUrl}
	response := authenticator.CheckPubkey(meta.Username, publicKey)
	if response == nil {
		fmt.Printf("[Pubkey] Authenticated: %s\n", meta.Username)
		return true, meta.Authenticated(meta.Username), nil
	}

	return false, meta.AuthFailed(), response
}

type configHandler struct {
}

// swagger:operation POST /config Configuration getUserConfiguration
//
// Fetches the configuration for a user/session
//
// ---
// parameters:
// - name: request
//   in: body
//   description: The configuration request
//   schema:
//     "$ref": "#/definitions/ConfigRequest"
// responses:
//   "200":
//     "$ref": "#/responses/ConfigResponse"

func (c *configHandler) OnConfig(request config.Request) (config.AppConfig, error) {
	cfg := config.AppConfig{}

	// this PVC assumes that request.Username is globally unique
	pvc := fmt.Sprintf("containerssh-volume-claim-%s", request.Username)
	vol := v1.Volume{Name: "containerssh-volume",
		VolumeSource: v1.VolumeSource{PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{ClaimName: pvc}}}
	cfg.Kubernetes.Pod.Spec.Volumes = append(cfg.Kubernetes.Pod.Spec.Volumes, vol)

	hostPathType := v1.HostPathType("DirectoryOrCreate")
	volumeShm := v1.Volume{Name: "containerssh-shm",
		VolumeSource: v1.VolumeSource{HostPath: &v1.HostPathVolumeSource{
			Path: fmt.Sprintf("/dev/shm/ofi_%s", request.AuthenticatedUsername),
			Type: &hostPathType,
		}}}
	cfg.Kubernetes.Pod.Spec.Volumes = append(cfg.Kubernetes.Pod.Spec.Volumes, volumeShm)

	image := fmt.Sprintf("%s/%s-%s:latest", appConfig.Registry, appConfig.BaseimagePrefix,
		request.Username)

	profilePath := "/opt/seccomp.json"
	seccompProfile := &v1.SeccompProfile{
		LocalhostProfile: &profilePath,
	}
	_container := v1.Container{
		Name:  "shell",
		Image: image,
		VolumeMounts: []v1.VolumeMount{
			{Name: "containerssh-volume", MountPath: "/home/containerssh"},
			{Name: "containerssh-shm", MountPath: "/dev/shm/ofi"},
		},
		Env: []v1.EnvVar{
			{Name: "CONTAINERSSH_CONNECTIONID", Value: request.ConnectionID},
		},
		SecurityContext: &v1.SecurityContext{
			AllowPrivilegeEscalation: pointer.BoolPtr(true),
			SeccompProfile:           seccompProfile,
		},
	}

	cfg.Kubernetes.Pod.Metadata.Annotations = map[string]string{
		"container.apparmor.security.beta.kubernetes.io/shell": "unconfined",
	}
	quantity := map[v1.ResourceName]resource.Quantity{
		"smarter-devices/fuse": *resource.NewQuantity(1, resource.DecimalSI),
		"smarter-devices/cxi0": *resource.NewQuantity(1, resource.DecimalSI),
	}
	_container.Resources.Requests = quantity
	_container.Resources.Limits = quantity
	cfg.Kubernetes.Pod.Spec.Containers = append(cfg.Kubernetes.Pod.Spec.Containers, _container)

	return cfg, nil
}

type UpdateRequest struct {
	Username  string `json:"username"`
	ImageName string `json:"image_name"`
}

//func HandleUpdate(writer goHttp.ResponseWriter, request *goHttp.Request) {
//	fmt.Printf("Update called\n")
//	d := json.NewDecoder(request.Body)
//	var req UpdateRequest
//	err := d.Decode(&req)
//	if err != nil {
//		writer.WriteHeader(404)
//		return
//	}
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//
//	get, err := etcdClient.Put(ctx, fmt.Sprintf("containerssh/%s", req.Username),
//		req.ImageName)
//	cancel()
//	if err != nil {
//		writer.WriteHeader(404)
//		return
//	}
//	fmt.Printf("%+v\n", get)
//
//	writer.WriteHeader(200)
//}

type handler struct {
	auth   goHttp.Handler
	config goHttp.Handler
}

func (h *handler) ServeHTTP(writer goHttp.ResponseWriter, request *goHttp.Request) {
	switch request.URL.Path {
	case "/password":
		fallthrough
	case "/pubkey":
		h.auth.ServeHTTP(writer, request)
	case "/config":
		h.config.ServeHTTP(writer, request)
	//case "/update":
	//	HandleUpdate(writer, request)
	default:
		writer.WriteHeader(404)
	}
}

func main() {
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

	arguments := parseArguments()
	if arguments.ConfigFile == "" {
		logger.Error("Did not provide a valid config file!")
		os.Exit(-1)
	}

	configFile, err := os.ReadFile(arguments.ConfigFile)
	if err != nil {
		logger.Error(fmt.Sprintf("Error while reading config file: %s\n", err))
		os.Exit(-1)
	}
	err = yaml.Unmarshal(configFile, &appConfig)
	if err != nil {
		logger.Error(fmt.Sprintf("Error while parsing config file: %s\n", err))
		os.Exit(-1)
	}

	authHTTPHandler := authWebhook.NewHandler(&authHandler{}, logger)
	configHTTPHandler, err := configWebhook.NewHandler(&configHandler{}, logger)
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
			auth:   authHTTPHandler,
			config: configHTTPHandler,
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
			println("Test Auth-Config Server is now running...")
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
			println("Stopping Test Auth-Config Server...")
			lifecycle.Stop(context.Background())
		}
	case <-stopped:
	}
}
