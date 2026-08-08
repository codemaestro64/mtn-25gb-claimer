package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const endpoint = "https://backend-shop.mtn.ng/graphql"
const maxRetries = 100
const retryInterval = 5 * time.Second

type Request struct {
	OperationName string `json:"operationName"`
	Variables     struct {
		Msisdn string `json:"msisdn"`
	} `json:"variables"`
	Query string `json:"query"`
}

var query = `query AnniversaryOfferClaim($msisdn: String!) {
  anniversaryOfferClaim(msisdn: $msisdn) {
    status
    message
    transaction_id
    __typename
  }
}`

func claim(client *http.Client, msisdn string) error {
	payload := Request{
		OperationName: "AnniversaryOfferClaim",
		Query:         query,
	}

	payload.Variables.Msisdn = msisdn

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest(
			http.MethodPost,
			endpoint,
			bytes.NewReader(body),
		)
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf(
				"[%s] attempt %d: request failed: %v\n",
				msisdn,
				attempt,
				err,
			)
		} else {
			responseBody, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()

			fmt.Printf(
				"[%s] attempt %d: HTTP %d\n",
				msisdn,
				attempt,
				resp.StatusCode,
			)

			if readErr != nil {
				fmt.Printf(
					"[%s] read error: %v\n",
					msisdn,
					readErr,
				)
			}

			// HTTP 200 = success.
			if resp.StatusCode == http.StatusOK {
				fmt.Printf("[%s] SUCCESS\n", msisdn)
				fmt.Printf("[%s] response: %s\n", msisdn, responseBody)
				return nil
			}
		}

		if attempt < maxRetries {
			fmt.Printf(
				"[%s] retrying in %s...\n",
				msisdn,
				retryInterval,
			)
			time.Sleep(retryInterval)
		}
	}

	return fmt.Errorf("max retries (%d) reached", maxRetries)
}

func main() {
	msisdns := []string{
		"070xxxxxxxx",
	}

	client := &http.Client{
		Timeout: 1 * time.Minute,
	}

	var wg sync.WaitGroup

	for _, msisdn := range msisdns {
		wg.Add(1)

		go func(msisdn string) {
			defer wg.Done()

			if err := claim(client, msisdn); err != nil {
				fmt.Printf("[%s] FAILED: %v\n", msisdn, err)
			}
		}(msisdn)
	}

	wg.Wait()

	fmt.Println("All MSISDNs processed.")
}
