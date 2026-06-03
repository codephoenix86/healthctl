package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

func ping(url string) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Head(url)
	if err != nil {
		fmt.Printf("[%s] is down or unreachable: %v\n", url, err)
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Printf("✅ [%s] is UP! (Status: %d)\n", url, resp.StatusCode)
	} else {
		fmt.Printf("⚠️ [%s] returned an error status: %d\n", url, resp.StatusCode)
	}
}

type Config struct {
	Endpoints []string `yaml:"endpoints"`
}

func main() {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Fatalf("Cannot read config file %v", err)
	}
	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		log.Fatalf("Error parsing yaml: %v", err)
	}
	for _, url := range config.Endpoints {
		ping(url)
	}
}
