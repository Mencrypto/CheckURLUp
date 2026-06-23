# URL Checker (Go)

A simple CLI tool written in Go that validates environments and their URLs using a YAML configuration file. It checks whether each URL is reachable and returns an HTTP `200 OK` response, then generates a summary report.

---

## Features

- Reads environments and URLs from a YAML file
- Checks HTTP status of each URL
- Supports checking a single environment via CLI argument
- Prints detailed results per URL
- Generates a summary report (Total / OK / Failed)
- Easy to compile into a standalone executable

---
## Requirements

- Go 1.20+ installed
- Internet connection (for URL checks)

---

## Installation

Clone the repository:

```bash
git clone https://github.com/Mencrypto/CheckURLUp.git
cd CheckURLUp
```
Install dependencies:
```
go mod tidy
```

## Configuration 

Tool uses a config.yml file with the following structure:

```
environments:
  - name: production
    urls:
      - https://www.google.com
      - https://api.github.com

  - name: staging
    urls:
      - https://staging.example.com
      - https://staging-api.example.com/health
```

## Usage

Run the tool for a specific environment:
```
go run . production
```
Or run the compiled binary:
```
./CheckURLUp production
```

## Build
### Linux
```
go build -o url-checker
```
### Windows (.exe)
```
GOOS=windows GOARCH=amd64 go build -o CheckURLUp.exe
```
Optimized build
```
go build -ldflags="-s -w" -o url-checker
```
Output Example
```
=== Environment: production ===
[OK]   https://www.google.com -> HTTP 200
[WARN] https://example.com -> HTTP 503
[FAIL] https://bad-url.com -> Connection error

====================================================
SUMMARY
====================================================
Environment          Total      OK         Failed
production           3          2          1
----------------------------------------------------
TOTAL                3          2          1
```