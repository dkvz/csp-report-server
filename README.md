# CSP report server
Golang project - HTTP server.

Recieves CSP reports from browsers and outputs them in a log file.

Limit POST requests for the reports to 32Kb on the single endpoint "/reports". Only accept JSON, output the entire JSON to the log formatted so it's readable.

Log an error when the body was too large, completely ignore if it's not JSON or not valid (parsable) JSON.

## Project structure
Put packages in "pkg".

## Config
Configured using env variables:

LOG_FILE="./csp.log"
PORT=6000

## Usage

Run with `go run .` (or build with `go build .`) and POST reports to `http://localhost:6000/reports`.

Requests with bodies larger than 32 KiB are rejected with HTTP 413 and logged as errors. Non-JSON and invalid JSON requests are silently ignored. The server shuts down cleanly on SIGINT/SIGTERM.
