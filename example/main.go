package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	astro96 "github.com/96astro/astro96-go"
)

func main() {
	client, err := astro96.NewClient(os.Getenv("ASTRO_API_KEY"))
	if err != nil {
		panic(err)
	}
	answer, err := client.PlanetPositions(context.Background(), map[string]any{
		"datetime":  "1990-10-18T14:30:00",
		"timezone":  "Asia/Kolkata",
		"latitude":  28.6139,
		"longitude": 77.209,
	})
	var apiErr *astro96.Error
	if errors.As(err, &apiErr) {
		fmt.Println("The API answered", apiErr.Status, apiErr.Code)
		return
	}
	if err != nil {
		panic(err)
	}
	fmt.Println(string(answer))
}
