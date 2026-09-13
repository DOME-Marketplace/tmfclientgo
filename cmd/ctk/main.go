package main

import (
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/DOME-Marketplace/tmfclient/api"
	"github.com/DOME-Marketplace/tmfclient/config"
	t "github.com/DOME-Marketplace/tmfclient/testing"
)

const (
	Equal     = t.Equal
	NotEqual  = t.NotEqual
	Exists    = t.Exists
	NotExists = t.NotExists
)

func main() {
	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Println("Error loading config:", err)
		return
	}

	test, err := t.NewTest(cfg)
	if err != nil {
		fmt.Println("Error creating test environment:", err)
		return
	}

	// ----------------------------------------------------
	// Step 1: Resource Creation
	// ----------------------------------------------------
	{
		step1 := test.AddStep("1", "TMFCreate /productOffering")

		objMap := api.NewTMFObjectFromMap(api.TMFObjectMap{
			"name":            "Fiber BroadBand 100Mbps",
			"lifecycleStatus": "In Design",
			"lastUpdate":      time.Now().UTC().Format(time.RFC3339),
			"@type":           api.ProductOffering,
		})

		obj, status, err := step1.TMFCreate("customer1", objMap, nil)
		if err != nil {
			step1.AddFailure(fmt.Sprintf("TMFCreate returned errors: %s with status: %d", err.Error(), status))
		} else {
			step1.Assert(Exists, "id", obj.ID(), "")
			step1.Assert(Exists, "href", obj.Href(), "")
			step1.Assert(Equal, "name", obj.Name(), "Fiber BroadBand 100Mbps")
			step1.Assert(Equal, "lifecycleStatus", obj.LifecycleStatus(), "In Design")
			step1.Assert(Equal, "@type", obj.Type(), api.ProductOffering)
		}

		step1.Log()

	}

	// If step 1 failed and targetId was not retrieved, stop execution early
	if test.Step("1").Object().ID() == "" {
		fmt.Println("Cannot proceed with subsequent steps because Context.targetId was not set.")
		test.PrintSummary()
		return
	}

	// ----------------------------------------------------
	// Step 2: Individual Entity Retrieval
	// ----------------------------------------------------
	{
		targetID := test.Step("1").Object().ID()
		step2 := test.AddStep("2", fmt.Sprintf("TMFGetOne /productOffering/%s", targetID))

		retrievedObj, _, err := step2.TMFGetOne("customer1", api.ProductOffering, targetID, nil)
		if err != nil {
			step2.AddFailure(fmt.Sprintf("TMFGetOne failed: %v", err))
		} else {
			step2.Assert(Equal, "id", retrievedObj.ID(), targetID)
			step2.Assert(Equal, "name", retrievedObj.Name(), "Fiber BroadBand 100Mbps")
			step2.Assert(Equal, "lifecycleStatus", retrievedObj.LifecycleStatus(), "In Design")
			step2.Assert(Equal, "@type", retrievedObj.Type(), api.ProductOffering)
			step2.Assert(Exists, "lastUpdate", retrievedObj.LastUpdate(), "")
		}

		step2.Log()
	}

	// ----------------------------------------------------
	// Step 3: Collection Retrieval & Filtering
	// ----------------------------------------------------
	{
		objID1 := test.Step("1").Object().ID()
		step3 := test.AddStep("3", "TMFGetList /productOffering")

		queryParams := url.Values{}
		queryParams.Set("id", objID1)
		objects, _, err := step3.TMFGetList("customer1", api.ProductOffering, queryParams, 0, 0, nil, nil)
		if err != nil {
			step3.AddFailure(fmt.Sprintf("TMFGetList failed: %v", err))
		} else {
			found := false
			for _, object := range objects {
				if object.ID() == objID1 {
					found = true
					break
				}
			}
			if !found {
				step3.AddFailure(fmt.Sprintf("Expected array to contain entry with id '%s', match not found", objID1))
			}
		}

		step3.Log()
	}

	// ----------------------------------------------------
	// Step 4: Resource Modification (JSON Merge Patch)
	// ----------------------------------------------------
	{
		objID1 := test.Step("1").Object().ID()
		step4 := test.AddStep("4", fmt.Sprintf("TMFPatch /productOffering/%s", objID1))

		patchedObj, _, err := step4.TMFPatch("customer1", objID1, api.ProductOffering, api.TMFObjectMap{
			"name":            "Fiber BroadBand 200Mbps",
			"lifecycleStatus": "Active",
			"version":         "1.1",
			"relatedParty":    test.Step("1").Object()["relatedParty"],
		}, nil)
		if err != nil {
			step4.AddFailure(fmt.Sprintf("TMFPatch failed: %v", err))
		} else {
			step4.Assert(Equal, "id", patchedObj.ID(), objID1)
			step4.Assert(Equal, "name", patchedObj.Name(), "Fiber BroadBand 200Mbps")
			step4.Assert(Equal, "lifecycleStatus", patchedObj.LifecycleStatus(), "Active")
			step4.Assert(Equal, "@type", patchedObj.Type(), api.ProductOffering)
			step4.Assert(Exists, "lastUpdate", patchedObj.LastUpdate(), "")
		}

		step4.Log()
	}

	// ----------------------------------------------------
	// Step 5: Verification of Updated State
	// ----------------------------------------------------
	{
		objID1 := test.Step("1").Object().ID()
		step5 := test.AddStep("5", fmt.Sprintf("TMFGetOne /productOffering/%s", objID1))

		retrievedObj, _, err := step5.TMFGetOne("customer1", api.ProductOffering, objID1, nil)
		if err != nil {
			step5.AddFailure(fmt.Sprintf("TMFGetOne failed: %v", err))
		} else {
			step5.Assert(Equal, "name", retrievedObj.Name(), "Fiber BroadBand 200Mbps")
			step5.Assert(Equal, "lifecycleStatus", retrievedObj.LifecycleStatus(), "Active")
			step5.Assert(Equal, "@type", retrievedObj.Type(), api.ProductOffering)
			step5.Assert(Exists, "lastUpdate", retrievedObj.LastUpdate(), "")
		}

		step5.Log()
	}

	// ----------------------------------------------------
	// Step 6: Resource Deletion
	// ----------------------------------------------------
	{
		objID1 := test.Step("1").Object().ID()
		step6 := test.AddStep("6", fmt.Sprintf("TMFDeleteOne /productOffering/%s", objID1))

		_, err := step6.TMFDeleteOne("customer1", api.ProductOffering, objID1, nil)
		if err != nil {
			step6.AddFailure(fmt.Sprintf("TMFDeleteOne failed: %v", err))
		}

		step6.Log()
	}

	// ----------------------------------------------------
	// Step 7: Negative Retrieval Test (Deletion Verification)
	// ----------------------------------------------------
	{
		objID1 := test.Step("1").Object().ID()
		step7 := test.AddStep("7", fmt.Sprintf("TMFGetOne (Negative) /productOffering/%s", objID1))

		_, _, err := step7.TMFGetOne("customer1", api.ProductOffering, objID1, nil)
		if err == nil {
			step7.AddFailure("Expected 404 Not Found error when retrieving deleted object, but request succeeded")
		}

		step7.Log()
	}

	test.PrintSummary()
}
