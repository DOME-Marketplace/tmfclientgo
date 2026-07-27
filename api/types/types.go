package types

import (
	_ "embed"

	"github.com/DOME-Marketplace/tmfclient/internal/errl"
	"github.com/goccy/go-yaml"
)

type Action struct {
	Resource string   // The resource name, e.g., "ProductOffering", "ProductSpecification"
	Action   string   // The action (synonim of the HTTP verb), e.g., "CREATE", "UPDATE"
	Required []string // A list of the required fields in the body of the request
	Fields   []string // A list of all the fields in the body of the request
}

type Resource struct {
	Public  bool
	Actions map[string]*Action
}

type Resources map[string]*Resource

var tmf_resource_requirements Resources

//go:embed tmf_operations.yaml
var tmfOperationsYAML []byte

// ParseActionDefinitions parses the YAML definition of the TMF resources and actions.
func ParseActionDefinitions() {
	// Parse the YAML definition
	if err := yaml.Unmarshal(tmfOperationsYAML, &tmf_resource_requirements); err != nil {
		panic(errl.Errorf("failed to unmarshal tmf_operations.yaml: %w", err))
	}
}

func GetResourceDefinition(resource string) *Resource {
	res, ok := tmf_resource_requirements[resource]
	if !ok {
		return nil
	}
	return res
}

func GetActionDefinition(resource string, action string) *Action {
	res := GetResourceDefinition(resource)
	if res == nil {
		return nil
	}

	act, ok := res.Actions[action]
	if !ok {
		return nil
	}

	return act

}
