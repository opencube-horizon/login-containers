package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	goHttp "net/http"
	"strconv"
	"strings"

	"go.containerssh.io/containerssh/auth"
)

type KanidmState struct {
	Choose   []string `json:"choose"`
	Continue []string `json:"continue"`
	Denied   string   `json:"denied"`
	Success  string   `json:"success"`
}

type KanidmResponse struct {
	SessionID string      `json:"sessionid"`
	State     KanidmState `json:"state"`
}

type Authenticator struct {
	Client    *goHttp.Client
	SessionId string
	Url       string
}

func (a *Authenticator) sendAuthRequest(body []byte) (*goHttp.Response, error) {
	req, _ := goHttp.NewRequest("POST", fmt.Sprintf("%s/auth", a.Url),
		bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-kanidm-auth-session-id", a.SessionId)

	resp, err := a.Client.Do(req)
	if err != nil {
		fmt.Printf("Error during init: %s\n", err)
		return nil, err
	}
	return resp, nil
}

func parseResponse(response *goHttp.Response) (KanidmResponse, error) {
	if response.StatusCode != 200 {
		return KanidmResponse{}, fmt.Errorf("invalid status code: %d (%s: %s) ",
			response.StatusCode, response.Status, response.Body)
	}
	if response.Header.Get("Content-Type") != "application/json" {
		return KanidmResponse{}, fmt.Errorf("response is not json (instead: %s)", response.Header.Get("Content-Type"))
	}

	content, _ := io.ReadAll(response.Body)
	defer response.Body.Close()
	var parsedResponse KanidmResponse
	err := json.Unmarshal(content, &parsedResponse)
	if err != nil {
		fmt.Printf("Error unmarshalling response: %s\n", err)
		fmt.Printf("Body: %s\n", content)
		return KanidmResponse{}, err
	}

	return parsedResponse, nil
}

func (a *Authenticator) password(password string) error {
	resp, err := a.sendAuthRequest([]byte(fmt.Sprintf(`{"step":{"cred": {"password":"%s"}}}`, password)))
	if resp == nil || err != nil {
		return err
	}
	response, err := parseResponse(resp)
	if err != nil {
		fmt.Printf("Error parsing response: %s\n", err)
		return err
	}

	if response.State.Success != "" && response.State.Denied == "" {
		return nil
	}

	return fmt.Errorf("access denied")
}

func (a *Authenticator) totp(password string, totp string) error {
	resp, err := a.sendAuthRequest([]byte(fmt.Sprintf(`{"step":{"cred": {"totp":%s}}}`, totp)))
	if resp == nil || err != nil {
		return err
	}
	response, err := parseResponse(resp)
	if err != nil {
		fmt.Printf("Error parsing response: %s\n", err)
		return err
	}

	for _, choice := range response.State.Continue {
		switch choice {
		case "password":
			return a.password(password)
		default:
			return fmt.Errorf("unsupported choices")
		}
	}

	return fmt.Errorf("access denied")
}

func (a *Authenticator) passwordmfa(password []byte) error {
	resp, err := a.sendAuthRequest([]byte(`{"step":{"begin":"passwordmfa"}}`))
	if resp == nil || err != nil {
		return err
	}
	response, err := parseResponse(resp)
	if err != nil {
		fmt.Printf("Error parsing response: %s\n", err)
		return err
	}

	password_str := string(password)
	if len(password_str) < 6 {
		return fmt.Errorf("password is invalid (does not contain TOTP code / is too short)")
	}
	totp := password_str[len(password_str)-6:]

	for _, choice := range response.State.Continue {
		switch choice {
		case "totp":
			return a.totp(password_str[:len(password_str)-6], totp)
		default:
			return fmt.Errorf("unsupported choices")
		}
	}

	return fmt.Errorf("access denied")
}

func (a *Authenticator) Authenticate(username string, password []byte) error {
	resp, err := a.sendAuthRequest([]byte(fmt.Sprintf(`{"step":{"init":"%s"}}`, username)))
	if resp == nil || err != nil {
		return err
	}
	response, err := parseResponse(resp)
	if err != nil {
		fmt.Printf("Error parsing response: %s\n", err)
		return err
	}

	a.SessionId = resp.Header.Get("X-kanidm-auth-session-id")

	for _, choice := range response.State.Choose {
		switch choice {
		case "passwordmfa":
			return a.passwordmfa(password)
		default:
			return fmt.Errorf("unsupported choices")
		}
	}

	return fmt.Errorf("access denied")
}

func (a *Authenticator) anonymousLogin() (error, string) {
	resp, err := a.sendAuthRequest([]byte(fmt.Sprintf(`{"step":{"init":"%s"}}`, "anonymous")))
	if resp == nil || err != nil {
		return err, ""
	}
	response, err := parseResponse(resp)
	if err != nil {
		return err, ""
	}

	a.SessionId = resp.Header.Get("X-kanidm-auth-session-id")

	resp, err = a.sendAuthRequest([]byte(`{"step":{"begin":"anonymous"}}`))
	if resp == nil || err != nil {
		return err, ""
	}
	response, err = parseResponse(resp)
	if err != nil {
		return err, ""
	}
	if len(response.State.Continue) == 0 {
		return errors.New("invalid state"), ""
	}
	if response.State.Continue[0] != "anonymous" {
		return errors.New("invalid state"), ""
	}

	resp, err = a.sendAuthRequest([]byte(`{"step":{"cred":"anonymous"}}`))
	if resp == nil || err != nil {
		return err, ""
	}
	response, err = parseResponse(resp)
	if err != nil {
		return err, ""
	}
	if response.State.Success != "" && response.State.Denied == "" {
		return nil, response.State.Success
	}

	return fmt.Errorf("access denied"), ""
}

func (a *Authenticator) CheckPubkey(username string, pubKey auth.PublicKey) error {
	err, token := a.anonymousLogin()
	if err != nil {
		return err
	}

	req, _ := goHttp.NewRequest("GET",
		fmt.Sprintf("%s/person/%s/_ssh_pubkeys", a.Url, username),
		nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("bearer %s", token))

	resp, err := a.Client.Do(req)
	if err != nil {
		fmt.Printf("Error during init: %s\n", err)
		return err
	}

	if resp.StatusCode != 200 {
		return fmt.Errorf("invalid status code: %d (%s: %s)",
			resp.StatusCode, resp.Status, resp.Body)
	}
	if resp.Header.Get("Content-Type") != "application/json" {
		return fmt.Errorf("response is not json (instead: %s)", resp.Header.Get("Content-Type"))
	}

	content, _ := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	var pubkeys []string
	err = json.Unmarshal(content, &pubkeys)
	if err != nil {
		fmt.Printf("Error unmarshalling response: %s\n", err)
		fmt.Printf("Body: %s\n", content)
		return err
	}

	requested_pubkey_subset := strings.Join(strings.Split(pubKey.PublicKey, " ")[:2], " ")
	for _, pubkey := range pubkeys {
		_pubkey := strings.Join(strings.Split(pubkey, " ")[:2], " ")
		if requested_pubkey_subset == _pubkey {
			return nil
		}
	}
	return fmt.Errorf("access denied")
}

func (a *Authenticator) GetGID(username string) (int, error) {
	err, token := a.anonymousLogin()
	if err != nil {
		return 0, err
	}
	req, _ := goHttp.NewRequest("GET",
		fmt.Sprintf("%s/person/%s/_attr/gidnumber", a.Url, username),
		nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("bearer %s", token))
	resp, err := a.Client.Do(req)
	if err != nil {
		fmt.Printf("Error during init: %s\n", err)
		return 0, err
	}

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("invalid status code: %d (%s: %s)",
			resp.StatusCode, resp.Status, resp.Body)
	}
	if resp.Header.Get("Content-Type") != "application/json" {
		return 0, fmt.Errorf("response is not json (instead: %s)", resp.Header.Get("Content-Type"))
	}

	content, _ := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	var ids []string
	err = json.Unmarshal(content, &ids)
	if err != nil {
		fmt.Printf("Error unmarshalling response: %s\n", err)
		fmt.Printf("Body: %s\n", content)
		return 0, err
	}

	if len(ids) == 0 {
		return 0, fmt.Errorf("no ids found")
	}

	id, err := strconv.Atoi(ids[0])
	if err != nil {
		return 0, err
	}
	return id, nil
}
