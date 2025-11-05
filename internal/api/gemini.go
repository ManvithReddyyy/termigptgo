package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

const APIURL = "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent"

type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func LoadAPIKey() string {
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		godotenv.Load()
		key = os.Getenv("GEMINI_API_KEY")
		if key == "" {
			color.Red("❌ Missing GEMINI_API_KEY. Set it in .env or environment.")
			os.Exit(1)
		}
	}
	return key
}

func QueryGemini(prompt string) string {
	apiKey := LoadAPIKey()
	body := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"role": "user",
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
	}

	jsonData, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", fmt.Sprintf("%s?key=%s", APIURL, apiKey), bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Sprintf("❌ Request failed: %v", err)
	}
	defer res.Body.Close()

	data, _ := ioutil.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		return fmt.Sprintf("❌ API Error: %s", string(data))
	}

	var response GeminiResponse
	json.Unmarshal(data, &response)
	if len(response.Candidates) > 0 && len(response.Candidates[0].Content.Parts) > 0 {
		return response.Candidates[0].Content.Parts[0].Text
	}
	return "(no response)"
}
