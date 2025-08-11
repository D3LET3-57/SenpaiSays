package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/spf13/cobra"
)

const BASE_URL = "https://api.animechan.io/v1"

// Structs matching the JSON structure
type Anime struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Character struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type QuoteData struct {
	Content   string    `json:"content"`
	Anime     Anime     `json:"anime"`
	Character Character `json:"character"`
}

type APIResponse struct {
	Status string    `json:"status"`
	Data   QuoteData `json:"data"`
}

func init() {
	rootCmd.AddCommand(quoteCmd)

	// Define flags for quoteCmd
	quoteCmd.Flags().BoolP("random", "r", false, "Get a random quote")
	quoteCmd.Flags().StringP("random-anime", "a", "", "Get a random quote from a specific anime")
	quoteCmd.Flags().StringP("random-character", "c", "", "Get a random quote from a specific character")
	quoteCmd.Flags().StringP("anime", "A", "", "Get a quote from a specific anime")
	quoteCmd.Flags().StringP("character", "C", "", "Get a quote from a specific character")
}

var quoteCmd = &cobra.Command{
	Use:   "quote",
	Short: "Get a random anime quote",
	Long:  `Fetch a random quote from a variety of anime sources.`,
	Run:   generateQuote,
}

func generateQuote(cmd *cobra.Command, args []string) {
	isRandom, _ := cmd.Flags().GetBool("random")
	randomAnime, _ := cmd.Flags().GetString("random-anime")
	randomCharacter, _ := cmd.Flags().GetString("random-character")
	Anime, _ := cmd.Flags().GetString("anime")
	Character, _ := cmd.Flags().GetString("character")

	if randomAnime != "" {
		resp, err := http.Get(BASE_URL + "/quotes/random?anime=" + randomAnime)
		if err != nil {
			log.Fatalf("Error fetching random quote: %v", err)
		}
		defer resp.Body.Close()

		var apiResponse APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
			log.Fatalf("Error decoding JSON response: %v", err)
		}

		if apiResponse.Status != "success" {
			log.Fatalf("API error: %v", apiResponse.Status)
		}

		quote := apiResponse.Data.Content
		anime := apiResponse.Data.Anime.Name
		character := apiResponse.Data.Character.Name

		fmt.Printf(
			"\n✨ Random Anime Quote ✨\n\n\"%s\"\n  — %s (from %s)\n\n",
			quote,
			character,
			anime,
		)
	}

	if randomCharacter != "" {
		resp, err := http.Get(BASE_URL + "/quotes/random?character=" + randomCharacter)
		if err != nil {
			log.Fatalf("Error fetching random quote: %v", err)
		}
		defer resp.Body.Close()

		var apiResponse APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
			log.Fatalf("Error decoding JSON response: %v", err)
		}

		if apiResponse.Status != "success" {
			log.Fatalf("API error: %v", apiResponse.Status)
		}

		quote := apiResponse.Data.Content
		anime := apiResponse.Data.Anime.Name
		character := apiResponse.Data.Character.Name

		fmt.Printf(
			"\n✨ Random Anime Quote ✨\n\n\"%s\"\n  — %s (from %s)\n\n",
			quote,
			character,
			anime,
		)
	}

	if Anime != "" {
		resp, err := http.Get(BASE_URL + "/quotes/?anime=" + Anime)
		if err != nil {
			log.Fatalf("Error fetching random quote: %v", err)
		}
		defer resp.Body.Close()

		var apiResponse APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
			log.Fatalf("Error decoding JSON response: %v", err)
		}

		if apiResponse.Status != "success" {
			log.Fatalf("API error: %v", apiResponse.Status)
		}

		quote := apiResponse.Data.Content
		anime := apiResponse.Data.Anime.Name
		character := apiResponse.Data.Character.Name

		fmt.Printf(
			"\n✨ Anime Quote ✨\n\n\"%s\"\n  — %s (from %s)\n\n",
			quote,
			character,
			anime,
		)
	}

	if Character != "" {
		resp, err := http.Get(BASE_URL + "/quotes/?character=" + Character)
		if err != nil {
			log.Fatalf("Error fetching random quote: %v", err)
		}
		defer resp.Body.Close()

		var apiResponse APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
			log.Fatalf("Error decoding JSON response: %v", err)
		}

		if apiResponse.Status != "success" {
			log.Fatalf("API error: %v", apiResponse.Status)
		}

		quote := apiResponse.Data.Content
		anime := apiResponse.Data.Anime.Name
		character := apiResponse.Data.Character.Name

		fmt.Printf(
			"\n✨ Anime Quote ✨\n\n\"%s\"\n  — %s (from %s)\n\n",
			quote,
			character,
			anime,
		)
	}

	if isRandom {
		resp, err := http.Get(BASE_URL + "/quotes/random")
		if err != nil {
			log.Fatalf("Error fetching random quote: %v", err)
		}
		defer resp.Body.Close()

		var apiResponse APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
			log.Fatalf("Error decoding JSON response: %v", err)
		}

		if apiResponse.Status != "success" {
			log.Fatalf("API error: %v", apiResponse.Status)
		}

		quote := apiResponse.Data.Content
		anime := apiResponse.Data.Anime.Name
		character := apiResponse.Data.Character.Name

		fmt.Printf(
			"\n✨ Anime Quote ✨\n\n\"%s\"\n  — %s (from %s)\n\n",
			quote,
			character,
			anime,
		)
	}

}
