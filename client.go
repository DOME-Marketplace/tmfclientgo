package tmfclient

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/DOME-Marketplace/tmfclient/api"
	"github.com/DOME-Marketplace/tmfclient/config"
	"github.com/DOME-Marketplace/tmfclient/internal/crypto"
	"github.com/DOME-Marketplace/tmfclient/token"
	"github.com/hesusruiz/utils/errl"
)

type TMFClient struct {
	machineCredential string
	did               string
	privateKey        *ecdsa.PrivateKey
	accessToken       string
	openidConfig      *config.OpenIDConfig
	tmForumURL        string
	httpClient        *http.Client
}

const schemaLocation = "https://raw.githubusercontent.com/DOME-Marketplace/tmf-api/refs/heads/main/DOME/ExternallyBilled.schema.json"

// NewClient creates a new Client.
// @param config: The configuration for the Client.
// @return *Client: The Client.
// @return error: An error if the Client cannot be created.
func New(cfg *config.Config) (*TMFClient, error) {

	// Get the Machine Credential from the file
	credential, err := os.ReadFile(cfg.MachineCredentialFile)
	if err != nil {
		return nil, errl.Errorf("error reading machine credential: %w", err)
	}
	machineCredential := strings.TrimSpace(string(credential))

	// Get the private key from the file
	privateKeyBytes, err := os.ReadFile(cfg.PrivateKeyFile)
	if err != nil {
		return nil, errl.Errorf("error reading private key: %w", err)
	}
	privateKeyHex := strings.TrimSpace(string(privateKeyBytes))

	// Strip any '0x' or '0X' prefix from the key and decode it
	hexKey := strings.TrimPrefix(string(privateKeyHex), "0x")
	hexKey = strings.TrimPrefix(hexKey, "0X")
	hexKey = strings.TrimSpace(hexKey)
	dBytes, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, errl.Errorf("failed to decode private key hex: %w", err)
	}

	// Create ECDSA Private Key from the raw private key
	curve := elliptic.P256()
	privateKey, err := ecdsa.ParseRawPrivateKey(curve, dBytes)
	if err != nil {
		return nil, errl.Errorf("error parsing private key: %w", err)
	}

	// For safety, derive the associated did:key from the private key and compare it to the configured value.
	didKey, err := crypto.DeriveDidKeyFromPrivateKey(privateKey)
	if err != nil {
		return nil, errl.Errorf("error deriving did:key from private key: %w", err)
	}

	if didKey != cfg.MyDidkey {
		return nil, errl.Errorf("the private key does not correspond to the did:key in the configuration")
	}

	openidConfig, err := config.NewOpenIDConfig(cfg.VerifierServer)
	if err != nil {
		return nil, err
	}

	// Get an access token from the Verifier server
	accessToken, err := token.TokenRequest(context.TODO(),
		openidConfig.TokenEndpoint,
		machineCredential,
		cfg.MyDidkey,
		cfg.VerifierServer,
		privateKey, nil)
	if err != nil {
		return nil, err
	}

	// Create a new http client with a timeout
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	c := &TMFClient{
		openidConfig:      openidConfig,
		machineCredential: machineCredential,
		did:               cfg.MyDidkey,
		privateKey:        privateKey,
		accessToken:       accessToken,
		tmForumURL:        cfg.TMForumBaseURL,
		httpClient:        httpClient,
	}

	return c, nil

}

// TMFDeleteOne sends a DELETE request to the remote server.
func (c *TMFClient) TMFDeleteOne(resourceName string, id string, headers map[string]string) error {
	path, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return errl.Errorf("failed to get path prefix: %w", err)
	}
	path = fmt.Sprintf("%s/%s", path, id)
	resp, body, err := c.do("DELETE", path, nil, headers)
	if err != nil {
		return errl.Errorf("remote server returned error: %w", err)
	}

	if resp.StatusCode >= 300 || resp.StatusCode < 200 {
		slog.Error("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode), slog.String("response_body", string(body)), slog.String("path", path))
		return errl.Errorf("remote server returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil

}

// TMFGetOne sends a GET request to the remote server to retrieve a single object of a specific type.
// @param resourceName: The name of the resource type to retrieve.
// @param id: The ID of the resource to retrieve.
// @param headers: The headers to send with the request.
// @return api.TMFObjectMap: The object retrieved from the remote server.
// @return error: An error if the request fails.
func (c *TMFClient) TMFGetOne(resourceName string, id string, headers map[string]string) (api.TMFObjectMap, error) {

	path, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return nil, errl.Errorf("failed to get path prefix: %w", err)
	}
	path = fmt.Sprintf("%s/%s", path, id)

	resp, responseBody, err := c.do("GET", path, nil, headers)
	if err != nil {
		return nil, errl.Errorf("remote server returned error: %w", err)
	}

	if resp.StatusCode >= 300 || resp.StatusCode < 200 {
		slog.Error("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode), slog.String("response_body", string(responseBody)), slog.String("path", path))

		return nil, errl.Errorf("remote server returned status %d: %s", resp.StatusCode, string(responseBody))
	}

	obj, err := api.NewTMFObjectMapFromBytes(resourceName, responseBody)
	if err != nil {
		return nil, errl.Errorf("failed to bind request body: %w", err)
	}

	validation := obj.Validate(resourceName)
	if len(validation.Errors) > 0 {
		var errs []error
		for _, vErr := range validation.Errors {
			err := errl.Errorf("validation error on field '%s': %s (code: %s)", vErr.Field, vErr.Message, vErr.Code)
			errs = append(errs, err)
			slog.Error("validation error", slog.String("error", err.Error()))
		}
		return nil, errl.Errorf("validation failed: %v", errs)
	}

	return obj, nil

}

// processObject is a function provided by the caller of GetAllObjectsOfType which processes an object of a specific type.
// It takes the object type and the object being processed as input.
// It returns the processed object, a boolean indicating whether to continue processing, and an error if any.
// If processObject returns false, it means that the caller wants to stop processing the objects.
type processObject func(obj api.TMFObjectMap) (api.TMFObjectMap, bool, error)

// TMFGetList retrieves a list of TMF objects from the remote server.
// It does not perform any validation of the objects, but delegates it to the processObject callback provided by the caller.
func (c *TMFClient) TMFGetList(
	resourceName string,
	queryParams url.Values,
	pageSize int,
	pageOffset int,
	headers map[string]string,
	processObject processObject,
) ([]api.TMFObjectMap, error) {

	var baseParams string

	if pageSize == 0 {
		pageSize = 10
	}

	// Build the parameters to send to the remote server
	if len(queryParams) > 0 {
		baseParams = queryParams.Encode()
	}

	// Build the base path including parameters for the request to the remote server
	// The path is terminated with '&' or '?' because we will add the paging parameters later
	basePath, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return nil, errl.Errorf("failed to get path prefix: %w", err)
	}
	if baseParams != "" {
		basePath += "?" + baseParams + "&"
	} else {
		basePath += "?"
	}

	// Build the full path and ask the server for the specified page of objects
	path := basePath + "limit=" + strconv.Itoa(pageSize) + "&offset=" + strconv.Itoa(pageOffset)

	slog.Debug("sending request to remote", "path", path)

	resp, body, err := c.do("GET", path, nil, headers)
	if err != nil {
		return nil, errl.Errorf("remote server returned error: %w", err)
	}

	// Check the content type of the response and return an error if it is not JSON
	if !strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		return nil, errl.Errorf("remote server returned non-JSON content type: %s", resp.Header.Get("Content-Type"))
	}

	if resp.StatusCode >= 300 {
		slog.Error("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode), slog.String("response_body", string(body)), slog.String("path", path))

		var errMsgs []string
		var errorResponse map[string]any
		if jsonErr := json.Unmarshal(body, &errorResponse); jsonErr == nil {
			if reason, ok := errorResponse["reason"].(string); ok {
				errMsgs = append(errMsgs, reason)
			}
			if message, ok := errorResponse["message"].(string); ok {
				errMsgs = append(errMsgs, message)
			}
		}

		if len(errMsgs) > 0 {
			return nil, errl.Errorf("remote server returned status %d: %s", resp.StatusCode, strings.Join(errMsgs, ", "))
		}

		return nil, errl.Errorf("remote server returned status %d: %s", resp.StatusCode, string(body))
	}

	var objects []api.TMFObjectMap
	if err := json.Unmarshal(body, &objects); err != nil {
		return nil, errl.Errorf("remote server returned invalid JSON: %w", err)
	}

	// Process each object with the user-supplied logic
	var cont bool
	if processObject != nil {
		for i := range objects {
			objects[i], cont, err = processObject(objects[i])
			// In case of error we just log it and continue with the next object
			if err != nil {
				err = errl.Error(err)
				slog.Error("processing object", "object_id", objects[i].ID(), "error", err)
			}
			// If the user wants to stop processing, we return the objects retrieved so far
			if !cont {
				return objects, nil
			}
		}
	}

	return objects, nil
}

func (c *TMFClient) TMFCreate(objMap api.TMFObjectMap, headers map[string]string) (api.TMFObjectMap, []error) {

	resourceName := objMap.Name()
	if resourceName == "" {
		return nil, []error{errl.Errorf("resource name is required")}
	}

	// Make sure the object has "@schemaLocation" attribute set
	objMap["@schemaLocation"] = schemaLocation

	requestBody, err := json.Marshal(objMap)
	if err != nil {
		return nil, []error{errl.Errorf("failed to marshall object: %w", err)}
	}

	path, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return nil, []error{errl.Errorf("failed to get path: %w", err)}
	}

	resp, responseBody, err := c.do("POST", path, requestBody, headers)
	if err != nil {
		return nil, []error{errl.Errorf("remote server returned error: %w", err)}
	}

	if resp.StatusCode != http.StatusCreated {
		slog.Error("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode), slog.String("response_body", string(responseBody)), slog.String("path", path))

		var errs []error
		// Try to parse the response body as a TMF error format or generic map
		var errorResponse map[string]any
		if jsonErr := json.Unmarshal(responseBody, &errorResponse); jsonErr == nil {
			if reason, ok := errorResponse["reason"].(string); ok {
				errs = append(errs, errl.Errorf("remote server returned status %d: %s", resp.StatusCode, reason))
			}
			if message, ok := errorResponse["message"].(string); ok {
				errs = append(errs, errl.Errorf("remote server message: %s", message))
			}
		}

		if len(errs) == 0 {
			errs = append(errs, errl.Errorf("unexpected status code: %d, response body: %s", resp.StatusCode, string(responseBody)))
		}
		return nil, errs
	}

	obj, err := api.NewTMFObjectMapFromBytes(resourceName, responseBody)
	if err != nil {
		return nil, []error{errl.Errorf("failed to bind request body: %w", err)}
	}

	validation := obj.Validate(resourceName)
	if len(validation.Errors) > 0 {
		var errs []error
		for _, vErr := range validation.Errors {
			errs = append(errs, errl.Errorf("validation error on field '%s': %s (code: %s)", vErr.Field, vErr.Message, vErr.Code))
		}
		return nil, errs
	}

	return obj, nil

}

// TMFPatch updates an existing TMF object with the specified fields.
// It returns the updated object and a list of errors if any.
func (c *TMFClient) TMFPatch(patchMap api.TMFObjectMap, headers map[string]string) (api.TMFObjectMap, []error) {

	id := patchMap.ID()
	if id == "" {
		return nil, []error{errl.Errorf("object ID is required for patch")}
	}

	resourceName := patchMap.Name()
	if resourceName == "" {
		return nil, []error{errl.Errorf("resource name is required")}
	}

	// Make sure the object has "@schemaLocation" attribute set
	patchMap["@schemaLocation"] = schemaLocation

	requestBody, err := json.Marshal(patchMap)
	if err != nil {
		return nil, []error{errl.Errorf("failed to marshall object: %w", err)}
	}

	path, err := config.ExternalUpstreamTMFPath(resourceName)
	path = fmt.Sprintf("%s/%s", path, id)

	resp, responseBody, err := c.do("PATCH", path, requestBody, headers)
	if err != nil {
		return nil, []error{errl.Errorf("remote server returned error: %w", err)}
	}

	if resp.StatusCode >= 300 {
		slog.Error("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode), slog.String("response_body", string(responseBody)), slog.String("path", path))

		var errs []error
		// Try to parse the response body as a TMF error format or generic map
		var errorResponse map[string]any
		if jsonErr := json.Unmarshal(responseBody, &errorResponse); jsonErr == nil {
			if reason, ok := errorResponse["reason"].(string); ok {
				errs = append(errs, errl.Errorf("remote server returned status %d: %s", resp.StatusCode, reason))
			}
			if message, ok := errorResponse["message"].(string); ok {
				errs = append(errs, errl.Errorf("remote server message: %s", message))
			}
		}

		if len(errs) == 0 {
			errs = append(errs, errl.Errorf("unexpected status code: %d, response body: %s", resp.StatusCode, string(responseBody)))
		}
		return nil, errs
	}

	obj, err := api.NewTMFObjectMapFromBytes(resourceName, responseBody)
	if err != nil {
		return nil, []error{errl.Errorf("failed to bind request body: %w", err)}
	}

	validation := obj.Validate(resourceName)
	if len(validation.Errors) > 0 {
		var errs []error
		for _, vErr := range validation.Errors {
			errs = append(errs, errl.Errorf("validation error on field '%s': %s (code: %s)", vErr.Field, vErr.Message, vErr.Code))
		}
		return nil, errs
	}

	return obj, nil

}

// do sends an HTTP request to the remote server.
// It uses the BaseURL and PathPrefix for the server from the configuration.
func (c *TMFClient) do(method, path string, body []byte, headers map[string]string) (*http.Response, []byte, error) {

	url := fmt.Sprintf("%s%s", c.tmForumURL, path)

	slog.Info("sending", slog.String("method", method), "url", url)

	var req *http.Request
	var err error

	if body != nil {
		req, err = http.NewRequest(method, url, bytes.NewReader(body))
	} else {
		req, err = http.NewRequest(method, url, nil)
	}

	if err != nil {
		return nil, nil, errl.Errorf("failed to create request for %s: %w", url, err)
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Authorization", "Bearer "+c.accessToken)

	for key, value := range headers {
		req.Header.Add(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, errl.Errorf("error sending %s request to %s: %w", method, url, err)
	}

	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, errl.Errorf("failed to read response body: %w", err)
	}

	return resp, responseBody, nil
}
