// Print a constraints request body without contacting VediSMM.
package main

import (
	"encoding/json"
	"log"
	"os"

	vedismm "github.com/VediSMM/sdk-go"
)

func main() {
	body := map[string]any{
		"account_ids":     []int{42},
		"media_ids":       []int{101, 102},
		"vk_photo_layout": vedismm.VKPhotoLayoutGrid,
	}
	if err := json.NewEncoder(os.Stdout).Encode(body); err != nil {
		log.Fatal(err)
	}
}
