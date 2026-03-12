# Concurrent Website Metadata Fetcher (Go)

> A concurrent CLI tool built in Go to analyze website metadata using worker pools.

A CLI tool written in Go that concurrently fetches metadata from multiple websites.

## Features

- Worker pool concurrency
- HTTP requests with timeout
- Extracts page titles
- Reads URLs from file
- Outputs results as JSON
- Configurable via CLI

---

## Usage

Run the program by passing an input file containing URLs and an output JSON file.

```bash
go run main.go urls.txt results.json
```

Example `urls.txt` file:

```
https://golang.org
https://github.com
https://google.com
https://stackoverflow.com
```

---

## Example Output

The program generates a JSON file (`results.json`) like this:

```json
[
  {
    "url": "https://github.com",
    "status": 200,
    "title": "GitHub: Let’s build from here",
    "response_time": 387417000
  },
  {
    "url": "https://google.com",
    "status": 200,
    "title": "Google",
    "response_time": 553526000
  }
]
```

---

## Project Structure

```
go-concurrent-metadata-fetcher
│
├── main.go
├── urls.txt
├── go.mod
├── results.json
└── README.md
```

---

## Concepts Used

This project demonstrates:

- Goroutines
- Channels
- Worker Pools
- WaitGroups
- HTTP Client with timeout
- Regex parsing
- File I/O
- JSON encoding
- CLI arguments

---

## Author

Peyush Sharma