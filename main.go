package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Environments []Environment `yaml:"environments"`
}

type Environment struct {
	Name string   `yaml:"name"`
	URLs []string `yaml:"urls"`
}

type Summary struct {
	Total  int
	OK     int
	Failed int
}

func main() {

    if len(os.Args) < 2 {
        fmt.Println("Usage:")
        fmt.Println("  checkupurlup <environment>")
        os.Exit(1)
    }

    targetEnv := strings.ToLower(os.Args[1])

	data, err := os.ReadFile("config.yml")
	if err != nil {
		fmt.Printf("Error reading config.yml: %v\n", err)
		os.Exit(1)
	}

	var config Config

	if err := yaml.Unmarshal(data, &config); err != nil {
		fmt.Printf("Error parsing YAML: %v\n", err)
		os.Exit(1)
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	found := false
    summaries := make(map[string]Summary)

    for _, env := range config.Environments {
        if strings.ToLower(env.Name) != targetEnv {
            continue
        }

        found = true

        fmt.Printf("\n=== Environment: %s ===\n", env.Name)

        summary := Summary{}

        for _, url := range env.URLs {
            summary.Total++

            if checkURL(client, url) {
                summary.OK++
            } else {
                summary.Failed++
            }
        }

        summaries[env.Name] = summary
    }

    if !found {
        fmt.Printf("Environment '%s' not found in config.yml\n", targetEnv)
        os.Exit(1)
    }

    printSummary(summaries)
}

func checkURL(client *http.Client, url string) bool {
	resp, err := client.Get(url)

	if err != nil {
		fmt.Printf("[FAIL] %s -> Connection error: %v\n", url, err)
		return false
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		fmt.Printf("[OK]   %s -> HTTP %d\n", url, resp.StatusCode)
		return true
	}

	fmt.Printf("[WARN] %s -> HTTP %d\n", url, resp.StatusCode)
	return false
}

func printSummary(summaries map[string]Summary) {
	fmt.Println("\n====================================================")
	fmt.Println("SUMMARY")
	fmt.Println("====================================================")
	fmt.Printf("%-20s %-10s %-10s %-10s\n",
		"Environment", "Total", "OK", "Failed")

	var grandTotal, grandOK, grandFailed int

	for env, summary := range summaries {
		fmt.Printf("%-20s %-10d %-10d %-10d\n",
			env,
			summary.Total,
			summary.OK,
			summary.Failed)

		grandTotal += summary.Total
		grandOK += summary.OK
		grandFailed += summary.Failed
	}

	fmt.Println("----------------------------------------------------")
	fmt.Printf("%-20s %-10d %-10d %-10d\n",
		"TOTAL",
		grandTotal,
		grandOK,
		grandFailed)
}