package tmfclient

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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
	"resty.dev/v3"
)

type Identity struct {
	name              string
	machineCredential string
	did               string
	privateKey        *ecdsa.PrivateKey
	accessToken       string
}

func (i *Identity) AccessToken() string {
	return i.accessToken
}

func (i *Identity) Name() string {
	return i.name
}

func (i *Identity) Did() string {
	return i.did
}

func (i *Identity) PrivateKey() *ecdsa.PrivateKey {
	return i.privateKey
}

func NewIdentity(cfg *config.IdentityConfig, openidConfig *config.OpenIDConfig, verifierURL string) (*Identity, error) {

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

	if didKey != cfg.Didkey {
		return nil, errl.Errorf("the private key does not correspond to the did:key in the configuration")
	}

	// Get an access token from the Verifier server
	accessToken, err := token.TokenRequest(context.TODO(),
		openidConfig.TokenEndpoint,
		machineCredential,
		cfg.Didkey,
		verifierURL,
		privateKey, nil)
	if err != nil {
		return nil, err
	}

	return &Identity{
		name:              cfg.Name,
		machineCredential: machineCredential,
		did:               cfg.Didkey,
		privateKey:        privateKey,
		accessToken:       accessToken,
	}, nil

}

type TMFClient struct {
	identities   map[string]*Identity
	openidConfig *config.OpenIDConfig
	tmForumURL   string
	restyClient  *resty.Client
}

func (c *TMFClient) Identities() map[string]*Identity {
	return c.identities
}

// NewClient creates a new TMFClient.
// @param config: The configuration for the TMFClient.
// @return *TMFClient.
// @return error: An error if the TMFClient cannot be created.
func New(cfg *config.Config) (*TMFClient, error) {

	// get the openid config from the verifier
	openidConfig, err := config.NewOpenIDConfig(cfg.VerifierURL)
	if err != nil {
		return nil, err
	}

	// create a map of identities, with their names as keys
	identities := make(map[string]*Identity, len(cfg.Identities))
	for _, identityConfig := range cfg.Identities {
		identity, err := NewIdentity(&identityConfig, openidConfig, cfg.VerifierURL)
		if err != nil {
			return nil, errl.Errorf("error creating identity '%s': %w", identityConfig.Name, err)
		}
		identities[identity.name] = identity
	}

	// Create a new Resty client with timeout, basic retry, and circuit breaking configuration
	restyClient := resty.New().
		SetTimeout(10 * time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(500 * time.Millisecond).
		SetRetryMaxWaitTime(3 * time.Second).
		SetCircuitBreaker(resty.NewCircuitBreakerCount(5, 1, 30*time.Second))

	c := &TMFClient{
		openidConfig: openidConfig,
		tmForumURL:   cfg.TMForumBaseURL,
		restyClient:  restyClient,
		identities:   identities,
	}

	return c, nil

}

// TMFDeleteOne sends a DELETE request to the remote server.
// @param identityName: The name of the identity to use for the request.
// @param resourceName: The name of the resource to delete.
// @param id: The ID of the resource to delete.
// @param headers: Optional headers to include in the request. The authentication header is added automatically.
// @return int: The status code of the response.
// @return error: An error if the request fails.
func (c *TMFClient) TMFDeleteOne(identityName string, resourceName string, id string, headers map[string]string) (int, error) {

	path, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return -1, errl.Errorf("failed to get path prefix: %w", err)
	}
	path = fmt.Sprintf("%s/%s", path, id)
	resp, body, err := c.do(identityName, "DELETE", path, nil, headers)
	if err != nil {
		return -1, errl.Errorf("remote server returned error: %w", err)
	}

	if resp.StatusCode() >= 300 || resp.StatusCode() < 200 {
		return resp.StatusCode(), errl.Errorf("remote server returned status %d: %s", resp.StatusCode(), string(body))
	}

	return resp.StatusCode(), nil

}

// TMFGetOne sends a GET request to the remote server to retrieve a single object of a specific type.
// @param resourceName: The name of the resource type to retrieve.
// @param id: The ID of the resource to retrieve.
// @param headers: The headers to send with the request. The authentication header is added automatically.
// @return api.TMFObjectMap: The object retrieved from the remote server.
// @return error: An error if the request fails.
func (c *TMFClient) TMFGetOne(identityName string, resourceName string, id string, headers map[string]string) (api.TMFObjectMap, int, error) {

	path, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return nil, -1, errl.Errorf("failed to get path prefix: %w", err)
	}
	path = fmt.Sprintf("%s/%s", path, id)

	resp, responseBody, err := c.do(identityName, "GET", path, nil, headers)
	if err != nil {
		return nil, -1, errl.Errorf("remote server returned error: %w", err)
	}

	if resp.StatusCode() >= 300 || resp.StatusCode() < 200 {
		return nil, resp.StatusCode(), errl.Errorf("remote server returned status %d: %s", resp.StatusCode(), string(responseBody))
	}

	obj, err := api.NewTMFObjectMapFromBytes(resourceName, responseBody)
	if err != nil {
		return nil, resp.StatusCode(), errl.Errorf("failed to bind request body: %w", err)
	}

	validation := obj.Validate(resourceName)
	if len(validation.Errors) > 0 {
		var errs []error
		for _, vErr := range validation.Errors {
			err := errl.Errorf("validation error on field '%s': %s (code: %s)", vErr.Field, vErr.Message, vErr.Code)
			errs = append(errs, err)
		}
		return nil, resp.StatusCode(), errors.Join(errs...)
	}

	return obj, resp.StatusCode(), nil

}

// processObject is a function provided by the caller of GetAllObjectsOfType which processes an object of a specific type.
// It takes the object type and the object being processed as input.
// It returns the processed object, a boolean indicating whether to continue processing, and an error if any.
// If processObject returns false, it means that the caller wants to stop processing the objects.
type processObject func(obj api.TMFObjectMap) (api.TMFObjectMap, bool, error)

// TMFGetList retrieves a list of TMF objects from the remote server.
// It does not perform any validation of the objects, but delegates it to the processObject callback provided by the caller.
// @param identityName: The name of the identity to use for the request.
// @param resourceName: The name of the resource type to retrieve.
// @param queryParams: The query parameters to send to the remote server.
// @param pageSize: The number of objects to retrieve per page.
// @param pageOffset: The offset of the first object to retrieve.
// @param headers: The headers to send with the request. The authentication header is added automatically.
// @param processObject: A callback function to process each object retrieved from the remote server.
// @return []api.TMFObjectMap: The list of objects retrieved from the remote server.
// @return error: An error if the request fails.
func (c *TMFClient) TMFGetList(
	identityName string,
	resourceName string,
	queryParams url.Values,
	pageSize int,
	pageOffset int,
	headers map[string]string,
	processObject processObject,
) ([]api.TMFObjectMap, int, error) {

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
		return nil, -1, errl.Errorf("failed to get path prefix: %w", err)
	}
	if baseParams != "" {
		basePath += "?" + baseParams + "&"
	} else {
		basePath += "?"
	}

	// Build the full path and ask the server for the specified page of objects
	path := basePath + "limit=" + strconv.Itoa(pageSize) + "&offset=" + strconv.Itoa(pageOffset)

	slog.Debug("sending request to remote", "path", path)

	resp, body, err := c.do(identityName, "GET", path, nil, headers)
	if err != nil {
		return nil, -1, errl.Errorf("remote server returned error: %w", err)
	}

	// Check the content type of the response and return an error if it is not JSON
	if !strings.Contains(resp.Header().Get("Content-Type"), "application/json") {
		return nil, resp.StatusCode(), errl.Errorf("remote server returned non-JSON content type: %s", resp.Header().Get("Content-Type"))
	}

	if resp.StatusCode() >= 300 {
		slog.Debug("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode()), slog.String("response_body", string(body)), slog.String("path", path))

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
			return nil, resp.StatusCode(), errl.Errorf("remote server returned status %d: %s", resp.StatusCode(), strings.Join(errMsgs, ", "))
		}

		return nil, resp.StatusCode(), errl.Errorf("remote server returned status %d: %s", resp.StatusCode(), string(body))
	}

	var objects []api.TMFObjectMap
	if err := json.Unmarshal(body, &objects); err != nil {
		return nil, resp.StatusCode(), errl.Errorf("remote server returned invalid JSON: %w", err)
	}

	// Process each object with the user-supplied logic
	var cont bool
	if processObject != nil {
		var errs []error
		for i := range objects {
			objects[i], cont, err = processObject(objects[i])
			// In case of error we just log it and continue with the next object
			if err != nil {
				err := errl.Errorf("processing object %s with error %w", objects[i].ID(), err)
				slog.Debug("processing object", "object_id", objects[i].ID(), "error", err)
				errs = append(errs, err)
			}
			// If the user wants to stop processing, we return the objects retrieved so far
			if !cont {
				return objects, resp.StatusCode(), nil
			}
		}
	}

	return objects, resp.StatusCode(), nil
}

// TMFCreate creates a new object. It returns no errors if the TMF server did not return an error, and the
// returned object passed some basic validations.
// @param identityName: The name of the identity to use for the request.
// @param objMap: The object to create.
// @param headers: The headers to send with the request. The authentication header is added automatically.
// @return api.TMFObjectMap: The object created by the remote server.
// @return error: An error if the request fails.
func (c *TMFClient) TMFCreate(identityName string, objMap api.TMFObjectMap, headers map[string]string) (api.TMFObjectMap, int, error) {

	resourceName := objMap.Type()
	if resourceName == "" {
		return nil, -1, errl.Errorf("object type is required")
	}

	requestBody, err := json.Marshal(objMap)
	if err != nil {
		return nil, -1, errl.Errorf("failed to marshall object: %w", err)
	}

	path, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return nil, -1, errl.Errorf("failed to get path: %w", err)
	}

	resp, responseBody, err := c.do(identityName, "POST", path, requestBody, headers)
	if err != nil {
		return nil, -1, errl.Errorf("remote server returned error: %w", err)
	}

	if resp.StatusCode() != http.StatusCreated {
		slog.Debug("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode()), slog.String("response_body", string(responseBody)), slog.String("path", path))

		var errs []error
		// Try to parse the response body as a TMF error format or generic map
		var errorResponse map[string]any
		if jsonErr := json.Unmarshal(responseBody, &errorResponse); jsonErr == nil {
			if reason, ok := errorResponse["reason"].(string); ok {
				errs = append(errs, errl.Errorf("remote server returned status %d: %s", resp.StatusCode(), reason))
			}
			if message, ok := errorResponse["message"].(string); ok {
				errs = append(errs, errl.Errorf("remote server message: %s", message))
			}
		}

		if len(errs) == 0 {
			errs = append(errs, errl.Errorf("unexpected status code: %d, response body: %s", resp.StatusCode(), string(responseBody)))
		}
		return nil, resp.StatusCode(), errors.Join(errs...)
	}

	obj, err := api.NewTMFObjectMapFromBytes(resourceName, responseBody)
	if err != nil {
		return nil, resp.StatusCode(), errl.Errorf("failed to bind request body: %w", err)
	}

	validation := obj.Validate(resourceName)
	if len(validation.Errors) > 0 {
		var errs []error
		for _, vErr := range validation.Errors {
			errs = append(errs, errl.Errorf("validation error on field '%s': %s (code: %s)", vErr.Field, vErr.Message, vErr.Code))
		}
		return nil, resp.StatusCode(), errors.Join(errs...)
	}

	return obj, resp.StatusCode(), nil

}

// TMFPatch updates an existing TMF object with the specified fields.
// It returns the updated object and a list of errors if any.
// @param identityName: The name of the identity to use for the request.
// @param id: The ID of the object to update.
// @param resourceName: The name of the resource type to update.
// @param patchMap: The object to update.
// @param headers: The headers to send with the request. The authentication header is added automatically.
// @return api.TMFObjectMap: The object updated by the remote server.
// @return error: An error if the request fails.
func (c *TMFClient) TMFPatch(identityName string, id string, resourceName string, patchMap api.TMFObjectMap, headers map[string]string) (api.TMFObjectMap, int, error) {

	if id == "" {
		return nil, -1, errl.Errorf("object ID is required for patch")
	}

	if resourceName == "" {
		return nil, -1, errl.Errorf("object type is required")
	}

	requestBody, err := json.Marshal(patchMap)
	if err != nil {
		return nil, -1, errl.Errorf("failed to marshall object: %w", err)
	}

	path, err := config.ExternalUpstreamTMFPath(resourceName)
	if err != nil {
		return nil, -1, errl.Errorf("failed to get path prefix: %w", err)
	}
	path = fmt.Sprintf("%s/%s", path, id)

	resp, responseBody, err := c.do(identityName, "PATCH", path, requestBody, headers)
	if err != nil {
		return nil, -1, errl.Errorf("remote server returned error: %w", err)
	}

	if resp.StatusCode() >= 300 {
		slog.Debug("unexpected status code from remote server", slog.Int("status_code", resp.StatusCode()), slog.String("response_body", string(responseBody)), slog.String("path", path))

		var errs []error
		// Try to parse the response body as a TMF error format or generic map
		var errorResponse map[string]any
		if jsonErr := json.Unmarshal(responseBody, &errorResponse); jsonErr == nil {
			if reason, ok := errorResponse["reason"].(string); ok {
				errs = append(errs, errl.Errorf("remote server returned status %d: %s", resp.StatusCode(), reason))
			}
			if message, ok := errorResponse["message"].(string); ok {
				errs = append(errs, errl.Errorf("remote server message: %s", message))
			}
		}

		if len(errs) == 0 {
			errs = append(errs, errl.Errorf("unexpected status code: %d, response body: %s", resp.StatusCode(), string(responseBody)))
		}
		return nil, resp.StatusCode(), errors.Join(errs...)
	}

	obj, err := api.NewTMFObjectMapFromBytes(resourceName, responseBody)
	if err != nil {
		return nil, resp.StatusCode(), errl.Errorf("failed to bind request body: %w", err)
	}

	validation := obj.Validate(resourceName)
	if len(validation.Errors) > 0 {
		var errs []error
		for _, vErr := range validation.Errors {
			errs = append(errs, errl.Errorf("validation error on field '%s': %s (code: %s)", vErr.Field, vErr.Message, vErr.Code))
		}
		return nil, resp.StatusCode(), errors.Join(errs...)
	}

	return obj, resp.StatusCode(), nil

}

// do sends an HTTP request to the remote server.
// It uses the BaseURL and PathPrefix for the server from the configuration.
func (c *TMFClient) do(identityName, method, path string, body []byte, headers map[string]string) (*resty.Response, []byte, error) {

	identity, ok := c.identities[identityName]
	if !ok {
		return nil, nil, errl.Errorf("identity %s not found", identityName)
	}

	url := fmt.Sprintf("%s%s", c.tmForumURL, path)

	slog.Debug("sending", slog.String("method", method), "url", url)

	req := c.restyClient.R().
		SetHeader("Content-Type", "application/json").
		SetHeader("Accept", "application/json").
		SetAuthToken(identity.accessToken)

	if len(headers) > 0 {
		req.SetHeaders(headers)
	}

	if len(body) > 0 {
		req.SetBody(body)
	}

	resp, err := req.Execute(method, url)
	if err != nil {
		return nil, nil, errl.Errorf("error sending %s request to %s: %w", method, url, err)
	}

	return resp, resp.Bytes(), nil
}
