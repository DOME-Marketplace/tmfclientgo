package testing

import (
	"fmt"
	"log/slog"
	"net/url"

	"github.com/DOME-Marketplace/tmfclient"
	"github.com/DOME-Marketplace/tmfclient/api"
	"github.com/DOME-Marketplace/tmfclient/config"
)

type Test struct {
	client      *tmfclient.TMFClient
	StepsNumber int
	Results     []*Step
}

func NewTest(cfg *config.Config) (*Test, error) {

	client, err := tmfclient.New(cfg)
	if err != nil {
		return nil, err
	}
	return &Test{
		client:      client,
		StepsNumber: 0,
		Results:     []*Step{},
	}, nil
}

func (c *Test) AddStep(name, description string) *Step {
	c.StepsNumber++
	r := &Step{
		StepNumber:  c.StepsNumber,
		Name:        name,
		Description: description,
		passed:      true,
		testEnv:     c,
	}
	c.Results = append(c.Results, r)
	return r
}

func (c *Test) GetResults() []*Step {
	return c.Results
}

func (c *Test) Step(name string) *Step {
	for _, step := range c.Results {
		if step.Name == name {
			return step
		}
	}
	panic("Step not found: " + name)
}

type Step struct {
	StepNumber  int
	Name        string
	Description string
	passed      bool
	Failures    []string
	testEnv     *Test
	obj         api.TMFObjectMap
}

func (c *Step) Object() api.TMFObjectMap {
	if c.obj == nil {
		panic("no object found in step " + c.Name)
	}
	return c.obj
}

func (c *Step) AddFailure(failure string) {
	c.passed = false
	c.Failures = append(c.Failures, failure)
}

// TMFCreate calls the TMFCreate method of the TMFClient.
// @param identityName: The name of the identity to use for the request.
// @param objMap: The object to create.
// @param headers: The headers to send with the request.
// @return api.TMFObjectMap: The object created by the remote server.
// @return error: An error if the request fails.
func (c *Step) TMFCreate(identityName string, objMap api.TMFObjectMap, headers map[string]string) (api.TMFObjectMap, int, error) {
	obj, status, err := c.testEnv.client.TMFCreate(identityName, objMap, headers)
	// Store the created object for future use
	c.obj = obj
	if obj == nil {
		slog.Warn("Object is nil")
	} else {
		slog.Debug(obj.String())
	}
	return obj, status, err
}

// TMFGetOne calls the TMFGetOne method of the TMFClient.
// @param identityName: The name of the identity to use for the request.
// @param resourceName: The name of the resource type to retrieve.
// @param id: The ID of the resource to retrieve.
// @param headers: The headers to send with the request.
// @return api.TMFObjectMap: The object retrieved from the remote server.
// @return error: An error if the request fails.
func (c *Step) TMFGetOne(identityName string, resourceName string, id string, headers map[string]string) (api.TMFObjectMap, int, error) {
	obj, status, err := c.testEnv.client.TMFGetOne(identityName, resourceName, id, headers)
	// Store the created object for future use
	c.obj = obj
	return obj, status, err
}

// TMFGetList calls the TMFGetList method of the TMFClient.
// @param identityName: The name of the identity to use for the request.
// @param resourceName: The name of the resource type to retrieve.
// @param queryParams: The query parameters to use for the request.
// @param offset: The offset to use for the request.
// @param limit: The limit to use for the request.
// @param headers: The headers to send with the request.
// @param processObject: The function to process the object.
// @return []api.TMFObjectMap: The objects retrieved from the remote server.
// @return int: The status code of the request.
// @return error: An error if the request fails.
func (c *Step) TMFGetList(identityName string, resourceName string, queryParams url.Values, offset int, limit int, headers map[string]string, processObject func(obj api.TMFObjectMap) (api.TMFObjectMap, bool, error)) ([]api.TMFObjectMap, int, error) {
	return c.testEnv.client.TMFGetList(identityName, resourceName, queryParams, offset, limit, headers, processObject)
}

// TMFPatch calls the TMFPatch method of the TMFClient.
// @param identityName: The name of the identity to use for the request.
// @param id: The ID of the object to update.
// @param resourceName: The name of the resource type to update.
// @param patchBody: The object to update.
// @param headers: The headers to send with the request.
// @return api.TMFObjectMap: The object updated by the remote server.
// @return int: The status code of the request.
// @return error: An error if the request fails.
func (c *Step) TMFPatch(identityName string, id string, resourceName string, patchBody api.TMFObjectMap, headers map[string]string) (api.TMFObjectMap, int, error) {
	obj, status, err := c.testEnv.client.TMFPatch(identityName, id, resourceName, patchBody, headers)
	// Store the created object for future use
	c.obj = obj
	return obj, status, err
}

// TMFDeleteOne calls the TMFDeleteOne method of the TMFClient.
// @param identityName: The name of the identity to use for the request.
// @param resourceName: The name of the resource type to delete.
// @param id: The ID of the resource to delete.
// @param headers: The headers to send with the request.
// @return int: The status code of the request.
// @return error: An error if the request fails.
func (c *Step) TMFDeleteOne(identityName string, resourceName string, id string, headers map[string]string) (int, error) {
	return c.testEnv.client.TMFDeleteOne(identityName, resourceName, id, headers)
}

// Log prints the result of the step to the console.
// @param sr: The step result to log.
func (sr *Step) Log() {
	status := "PASS"
	if !sr.passed {
		status = "FAIL"
	}
	fmt.Printf("[%s] [%s] %s\n", sr.Name, status, sr.Description)
	for _, f := range sr.Failures {
		fmt.Printf("    - %s\n", f)
	}
}

const (
	Equal     = 0
	NotEqual  = 1
	Different = 1
	Exists    = 2
	NotExists = 3
)

func (sr *Step) Assert(assertType int, field string, actual string, expected string) {
	switch assertType {
	case Equal:
		if actual != expected {
			sr.passed = false
			sr.Failures = append(sr.Failures, fmt.Sprintf("Expected '%s' to equal '%s', got '%s'", field, expected, actual))
		}
	case NotEqual:
		if actual == expected {
			sr.passed = false
			sr.Failures = append(sr.Failures, fmt.Sprintf("Expected '%s' not to be equal to '%s'", field, expected))
		}
	case Exists:
		if actual == "" {
			sr.passed = false
			sr.Failures = append(sr.Failures, fmt.Sprintf("Expected '%s' to exist", field))
		}
	case NotExists:
		if actual != "" {
			sr.passed = false
			sr.Failures = append(sr.Failures, fmt.Sprintf("Expected '%s' not to exist", field))
		}
	}
}

func (c *Test) PrintSummary() {
	totalSteps := len(c.Results)
	passedSteps := 0
	failedSteps := 0
	var nonCompliant []string

	for _, res := range c.Results {
		if res.passed {
			passedSteps++
		} else {
			failedSteps++
			for _, failure := range res.Failures {
				nonCompliant = append(nonCompliant, fmt.Sprintf("Step %d (%s): %s", res.StepNumber, res.Description, failure))
			}
		}
	}

	fmt.Println("\n==========================================")
	fmt.Println("TEST EXECUTION SUMMARY")
	fmt.Println("==========================================")
	fmt.Printf("Total Steps Run: %d\n", totalSteps)
	fmt.Printf("Total Passed Steps: %d\n", passedSteps)
	fmt.Printf("Total Failed Steps: %d\n", failedSteps)

	if len(nonCompliant) > 0 {
		fmt.Println("\nDetailed Non-Compliant Assertions:")
		for i, nc := range nonCompliant {
			fmt.Printf("  %d. %s\n", i+1, nc)
		}
	} else {
		fmt.Println("\nAll assertions compliant!")
	}
}
