# MTN Anniversary 25GB Claim Bot

A small Go script that automates claiming MTN's anniversary **25GB free data offer**.

The MTN claim server can become overloaded due to high demand, causing requests to fail even when the offer is available. This script automates the retry process so you don't have to repeatedly attempt the claim manually.

## How It Works

* Accepts a list of MTN phone numbers (MSISDNs).
* Sends a GraphQL request for each number.
* Processes multiple numbers concurrently using Go goroutines.
* Automatically retries failed claims every 5 seconds.
* Stops retrying a number once the claim succeeds.
* Displays the HTTP status code and response status for each attempt.

## Requirements

* Go 1.20+
* An MTN MSISDN eligible for the anniversary offer
* Access to the MTN GraphQL endpoint

## Usage

Clone the repository:

```bash
git clone <repository-url>
cd <project-directory>
```

Add the MSISDNs you want to process in `main.go`:

```go
msisdns := []string{
    "070xxxxxxxx",
    "080xxxxxxxx",
    "081xxxxxxxx",
}
```

Set the GraphQL endpoint:

```go
const endpoint = "https://example.com/graphql"
```

Then run:

```bash
go run .
```

Or build a standalone executable:

```bash
go build -o mtn-claim
./mtn-claim
```

## Example Output

```text
[070xxxxxxxx] attempt 1: HTTP 500
[070xxxxxxxx] failure: FAILED - Server overloaded
[070xxxxxxxx] retrying in 5 seconds...

[080xxxxxxxx] attempt 1: HTTP 200
[080xxxxxxxx] failure: PENDING - Try again later
[080xxxxxxxx] retrying in 5 seconds...

[081xxxxxxxx] attempt 2: HTTP 200
[081xxxxxxxx] SUCCESS — transaction: abc123
```

## Configuration

The retry interval can be changed from:

```go
time.Sleep(5 * time.Second)
```

The maximum number of attempts can also be adjusted in `claim()`.

## Disclaimer

Use this script only with phone numbers you own or are authorized to manage, and only while the MTN offer is legitimately available to you. Avoid excessive request rates that could place unnecessary load on the service.
