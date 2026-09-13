package main

import (
	"fmt"
	"os"

	"github.com/DOME-Marketplace/tmfclient"
	"github.com/DOME-Marketplace/tmfclient/config"
)

func main() {

	// Print the current directory
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Println("Error getting current directory:", err)
		return
	}
	fmt.Println("Current directory:", cwd)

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
		fmt.Println("Error creating TLS client:", err)
		return
	}

	identities := client.Identities()
	for name, id := range identities {
		fmt.Printf("Identity: %s\nToken: %s\n\n", name, id.AccessToken())
	}

}
