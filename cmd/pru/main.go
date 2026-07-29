package main

import (
	"fmt"
	"os"

	"github.com/DOME-Marketplace/tmfclient"
	"github.com/DOME-Marketplace/tmfclient/api"
	"github.com/DOME-Marketplace/tmfclient/config"
)

func main() {

	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	config, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Println("Error loading config:", err)
		return
	}

	client, err := tmfclient.New(config)
	if err != nil {
		fmt.Println("Error creating client:", err)
		return
	}

	// Create a productOffering
	productOffering, err := api.NewTMFObjectMapFromBytes(api.ProductOffering, []byte(`{
		"name": "Test Product Offering",
		"version": "1.0.0",
		"description": "This is a test product offering",
		"lifecycleStatus": "active"
	}`))
	if err != nil {
		fmt.Println("Error creating productOffering:", err)
		return
	}

	createdObject, errors := client.TMFCreate(productOffering, nil)
	if len(errors) > 0 {
		fmt.Println("Error creating productOffering:", errors)
		return
	}

	fmt.Printf("ProductOffering %s created successfully\n", createdObject.ID())
	fmt.Println(createdObject)

	// Get the object
	retrievedObject, err := client.TMFGetOne(api.ProductOffering, createdObject.ID(), nil)
	if err != nil {
		fmt.Println("Error getting productOffering:", err)
		return
	}

	fmt.Printf("ProductOffering %s retrieved successfully\n", retrievedObject.ID())
	fmt.Println(retrievedObject)

	// Delete the object
	err = client.TMFDeleteOne(api.ProductOffering, createdObject.ID(), nil)
	if err != nil {
		fmt.Println("Error deleting productOffering:", err)
		return
	}

	fmt.Println("ProductOffering deleted successfully")

	objects, error := client.TMFGetList(api.ProductOffering, nil, 0, 0, nil, nil)
	if error != nil {
		fmt.Println("Error getting objects:", error)
		return
	}

	fmt.Println("Client created successfully")
	fmt.Println("Objects retrieved:", len(objects))
	for _, obj := range objects {
		fmt.Println(obj)
	}

}
