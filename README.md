# CSP report server
Golang project - HTTP server. Has been mostly speed vibe coded.

Recieves CSP reports from browsers and outputs them in a log file.

Limit POST requests for the reports to 32Kb on the single endpoint "/reports". Only accept JSON, output the entire JSON to the log formatted so it's readable.

Requests with bodies larger than 32 KiB are rejected with HTTP 413 and logged as errors. Non-JSON and invalid JSON requests are silently ignored. The server shuts down cleanly on SIGINT/SIGTERM.

Log an error when the body was too large, completely ignore if it's not JSON or not valid (parsable) JSON.

**This project can easily be abused to write a ton of data, only use to debug CSP then shut it down**.

## Project structure
Put packages in "pkg".

## Config
Configured using env variables:

```
LOG_FILE="./csp.log"
PORT=6000
```

## Running the project
I use systemd and put the server behind a reverse proxy. I don't keep it online all the time.

The systemd unit will look for a .env file in the configured project root and use it to set the environment variables.
