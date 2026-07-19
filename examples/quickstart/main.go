package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	vedismm "github.com/VediSMM/sdk-go"
)

func main() {
	token := os.Getenv("VEDISMM_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "set VEDISMM_TOKEN before running this example")
		os.Exit(2)
	}
	sdk, err := vedismm.New(vedismm.WithAccessToken(token))
	if err != nil {
		panic(err)
	}
	response, err := sdk.Profile.GetMe(context.Background(), vedismm.CallOptions{})
	if err != nil {
		panic(err)
	}
	encoded, err := json.MarshalIndent(response.Data, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(encoded))
}
