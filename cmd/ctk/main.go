package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/DOME-Marketplace/tmfclient"
	"github.com/DOME-Marketplace/tmfclient/api"
	"github.com/DOME-Marketplace/tmfclient/config"
)

type Context struct {
	TargetID  string
	TheObject api.TMFObjectMap
}

type StepResult struct {
	StepNumber int
	Operation  string
	Passed     bool
	Failures   []string
}

func (sr StepResult) Log() {
	status := "PASS"
	if !sr.Passed {
		status = "FAIL"
	}
	fmt.Printf("[%d] %s -> [STATUS: %s]\n", sr.StepNumber, sr.Operation, status)
	for _, f := range sr.Failures {
		fmt.Printf("  - %s\n", f)
	}
}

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

	client, err := tmfclient.New(cfg)
	if err != nil {
		fmt.Println("Error creating client:", err)
		return
	}

	ctx := &Context{}
	var results []StepResult

	// ----------------------------------------------------
	// Step 1: Resource Creation
	// ----------------------------------------------------
	{
		res := StepResult{
			StepNumber: 1,
			Operation:  "TMFCreate /productOffering",
			Passed:     true,
		}

		payloadMap := map[string]any{
			"name":            "Fiber BroadBand 100Mbps",
			"lifecycleStatus": "In Design",
			"lastUpdate":      time.Now().UTC().Format(time.RFC3339),
			"@type":           api.ProductOffering,
		}
		obj := api.NewTMFObjectFromMap(payloadMap)

		createdObj, errs := client.TMFCreate(obj, nil)
		if len(errs) > 0 {
			res.Passed = false
			var errMsgs []string
			for _, e := range errs {
				errMsgs = append(errMsgs, e.Error())
			}
			res.Failures = append(res.Failures, fmt.Sprintf("TMFCreate returned errors: %s", strings.Join(errMsgs, "; ")))
		} else {
			if createdObj.ID() == "" {
				res.Passed = false
				res.Failures = append(res.Failures, "Expected response payload to contain non-empty 'id'")
			} else {
				ctx.TargetID = createdObj.ID()
			}

			if createdObj.Href() == "" {
				res.Passed = false
				res.Failures = append(res.Failures, "Expected response payload to contain non-empty 'href'")
			}

			if createdObj.Name() != "Fiber BroadBand 100Mbps" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'name' to equal 'Fiber BroadBand 100Mbps', got '%s'", createdObj.Name()))
			}

			if createdObj.LifecycleStatus() != "In Design" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'lifecycleStatus' to equal 'In Design', got '%s'", createdObj.LifecycleStatus()))
			}

			if createdObj.Type() != api.ProductOffering {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected '@type' to equal '%s', got '%s'", api.ProductOffering, createdObj.Type()))
			}
		}

		res.Log()
		results = append(results, res)
	}

	// If step 1 failed and targetId was not retrieved, stop execution early
	if ctx.TargetID == "" {
		fmt.Println("Cannot proceed with subsequent steps because Context.targetId was not set.")
		printSummary(results)
		return
	}

	// ----------------------------------------------------
	// Step 2: Individual Entity Retrieval
	// ----------------------------------------------------
	{
		res := StepResult{
			StepNumber: 2,
			Operation:  fmt.Sprintf("TMFGetOne /productOffering/%s", ctx.TargetID),
			Passed:     true,
		}

		retrievedObj, err := client.TMFGetOne(api.ProductOffering, ctx.TargetID, nil)
		if err != nil {
			res.Passed = false
			res.Failures = append(res.Failures, fmt.Sprintf("TMFGetOne failed: %v", err))
		} else {
			if retrievedObj.ID() != ctx.TargetID {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'id' to equal '%s', got '%s'", ctx.TargetID, retrievedObj.ID()))
			}

			if retrievedObj.Name() != "Fiber BroadBand 100Mbps" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'name' to equal 'Fiber BroadBand 100Mbps', got '%s'", retrievedObj.Name()))
			}

			if retrievedObj.LifecycleStatus() != "In Design" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'lifecycleStatus' to equal 'In Design', got '%s'", retrievedObj.LifecycleStatus()))
			}

			if retrievedObj.Type() != api.ProductOffering {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected '@type' to equal '%s', got '%s'", api.ProductOffering, retrievedObj.Type()))
			}

			if retrievedObj.LastUpdate() == "" {
				res.Passed = false
				res.Failures = append(res.Failures, "Expected 'lastUpdate' to be present")
			}

			ctx.TheObject = retrievedObj
		}

		res.Log()
		results = append(results, res)
	}

	// ----------------------------------------------------
	// Step 3: Collection Retrieval & Filtering
	// ----------------------------------------------------
	{
		res := StepResult{
			StepNumber: 3,
			Operation:  "TMFGetList /productOffering",
			Passed:     true,
		}

		queryParams := url.Values{}
		queryParams.Set("id", ctx.TargetID)
		objects, err := client.TMFGetList(api.ProductOffering, queryParams, 0, 0, nil, nil)
		if err != nil {
			res.Passed = false
			res.Failures = append(res.Failures, fmt.Sprintf("TMFGetList failed: %v", err))
		} else {
			found := false
			for _, item := range objects {
				if item.ID() == ctx.TargetID {
					found = true
					break
				}
			}
			if !found {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected array to contain entry with id '%s', match not found", ctx.TargetID))
			}
		}

		res.Log()
		results = append(results, res)
	}

	// ----------------------------------------------------
	// Step 4: Resource Modification (JSON Merge Patch)
	// ----------------------------------------------------
	{
		res := StepResult{
			StepNumber: 4,
			Operation:  fmt.Sprintf("TMFPatch /productOffering/%s", ctx.TargetID),
			Passed:     true,
		}

		id := ctx.TargetID
		resourceName := api.ProductOffering

		patchMap := api.TMFObjectMap{
			"name":            "Fiber BroadBand 200Mbps",
			"lifecycleStatus": "Active",
			"version":         "1.1",
			"relatedParty":    ctx.TheObject["relatedParty"],
		}

		patchedObj, errs := client.TMFPatch(id, resourceName, patchMap, nil)
		if len(errs) > 0 {
			res.Passed = false
			var errMsgs []string
			for _, e := range errs {
				errMsgs = append(errMsgs, e.Error())
			}
			res.Failures = append(res.Failures, fmt.Sprintf("TMFPatch returned errors: %s", strings.Join(errMsgs, "; ")))
		} else {
			if patchedObj.ID() != ctx.TargetID {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'id' to remain unchanged ('%s'), got '%s'", ctx.TargetID, patchedObj.ID()))
			}

			if patchedObj.Name() != "Fiber BroadBand 200Mbps" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'name' to equal 'Fiber BroadBand 200Mbps', got '%s'", patchedObj.Name()))
			}

			if patchedObj.LifecycleStatus() != "Active" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'lifecycleStatus' to equal 'Active', got '%s'", patchedObj.LifecycleStatus()))
			}
		}

		res.Log()
		results = append(results, res)
	}

	// ----------------------------------------------------
	// Step 5: Verification of Updated State
	// ----------------------------------------------------
	{
		res := StepResult{
			StepNumber: 5,
			Operation:  fmt.Sprintf("TMFGetOne /productOffering/%s", ctx.TargetID),
			Passed:     true,
		}

		retrievedObj, err := client.TMFGetOne(api.ProductOffering, ctx.TargetID, nil)
		if err != nil {
			res.Passed = false
			res.Failures = append(res.Failures, fmt.Sprintf("TMFGetOne failed: %v", err))
		} else {
			if retrievedObj.Name() != "Fiber BroadBand 200Mbps" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'name' to equal 'Fiber BroadBand 200Mbps', got '%s'", retrievedObj.Name()))
			}

			if retrievedObj.LifecycleStatus() != "Active" {
				res.Passed = false
				res.Failures = append(res.Failures, fmt.Sprintf("Expected 'lifecycleStatus' to equal 'Active', got '%s'", retrievedObj.LifecycleStatus()))
			}
		}

		res.Log()
		results = append(results, res)
	}

	// ----------------------------------------------------
	// Step 6: Resource Deletion
	// ----------------------------------------------------
	{
		res := StepResult{
			StepNumber: 6,
			Operation:  fmt.Sprintf("TMFDeleteOne /productOffering/%s", ctx.TargetID),
			Passed:     true,
		}

		err := client.TMFDeleteOne(api.ProductOffering, ctx.TargetID, nil)
		if err != nil {
			res.Passed = false
			res.Failures = append(res.Failures, fmt.Sprintf("TMFDeleteOne failed: %v", err))
		}

		res.Log()
		results = append(results, res)
	}

	// ----------------------------------------------------
	// Step 7: Negative Retrieval Test (Deletion Verification)
	// ----------------------------------------------------
	{
		res := StepResult{
			StepNumber: 7,
			Operation:  fmt.Sprintf("TMFGetOne (Negative) /productOffering/%s", ctx.TargetID),
			Passed:     true,
		}

		_, err := client.TMFGetOne(api.ProductOffering, ctx.TargetID, nil)
		if err == nil {
			res.Passed = false
			res.Failures = append(res.Failures, "Expected 404 Not Found error when retrieving deleted object, but request succeeded")
		}

		res.Log()
		results = append(results, res)
	}

	printSummary(results)
}

func printSummary(results []StepResult) {
	totalSteps := len(results)
	passedSteps := 0
	failedSteps := 0
	var nonCompliant []string

	for _, res := range results {
		if res.Passed {
			passedSteps++
		} else {
			failedSteps++
			for _, failure := range res.Failures {
				nonCompliant = append(nonCompliant, fmt.Sprintf("Step %d (%s): %s", res.StepNumber, res.Operation, failure))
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
