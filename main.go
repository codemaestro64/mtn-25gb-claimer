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

type Request struct {
	OperationName string `json:"operationName"`
	Variables     struct {
		Msisdn string `json:"msisdn"`
	} `json:"variables"`
	Query string `json:"query"`
}

type Response struct {
	Data struct {
		AnniversaryOfferClaim struct {
			Status        string `json:"status"`
			Message       string `json:"message"`
			TransactionID string `json:"transaction_id"`
		} `json:"anniversaryOfferClaim"`
	} `json:"data"`

	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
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
				"[%s] attempt %d: HTTP request failed: %v\n",
				msisdn,
				attempt,
				err,
			)
		} else {
			responseBody, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()

			// Always print the HTTP code when the request reaches the server.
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
			} else {
				var result Response

				if err := json.Unmarshal(responseBody, &result); err != nil {
					fmt.Printf(
						"[%s] invalid JSON response\n",
						msisdn,
					)
				} else if len(result.Errors) > 0 {
					fmt.Printf(
						"[%s] GraphQL error: %s\n",
						msisdn,
						result.Errors[0].Message,
					)
				} else {
					claim := result.Data.AnniversaryOfferClaim

					if claim.Status == "SUCCESS" {
						fmt.Printf(
							"[%s] SUCCESS — transaction: %s\n",
							msisdn,
							claim.TransactionID,
						)
						return nil
					}

					fmt.Printf(
						"[%s] failure: %s - %s\n",
						msisdn,
						claim.Status,
						claim.Message,
					)
				}
			}
		}

		if attempt < 10 {
			fmt.Printf(
				"[%s] retrying in 5 seconds...\n",
				msisdn,
			)
			time.Sleep(5 * time.Second)
		}
	}

	return fmt.Errorf("max retries reached")
}

func main() {
	msisdns := []string{
		"080xxxxxxxx",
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
