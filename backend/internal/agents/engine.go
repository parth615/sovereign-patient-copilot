package agents

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sovereign-copilot/backend/internal/database"
	"github.com/ledongthuc/pdf"
)

const ollamaURL = "http://localhost:11434/api/generate"
const modelName = "llama3"

type AgentResult struct {
	Vitals      string
	Suggestions string
	Citations   string
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

func ExtractPDFText(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf bytes.Buffer
	b, err := r.GetPlainText()
	if err != nil {
		return "", err
	}

	_, err = buf.ReadFrom(b)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

func callOllama(prompt string) string {
	reqBody := OllamaRequest{
		Model:  modelName,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Sprintf("Error marshaling request: %v", err)
	}

	resp, err := http.Post(ollamaURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Sprintf("Error contacting local LLM: %v", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Sprintf("Error reading response: %v", err)
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(bodyBytes, &ollamaResp); err != nil {
		return fmt.Sprintf("Error unmarshaling response: %v", err)
	}

	return ollamaResp.Response
}

func RunWorkflow(filePath string, eventChan chan<- string) (*AgentResult, error) {
	rawText, err := ExtractPDFText(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to extract text: %w", err)
	}

	eventChan <- "system_update"
	err = ProcessAndStorePDF(rawText, filePath)
	if err != nil {
		fmt.Printf("Qdrant indexing error: %v\n", err)
	}

	eventChan <- "scribe_start"
	vitalsResult := ExecuteScribeAgent(rawText)
	eventChan <- "scribe_data:" + vitalsResult

	eventChan <- "specialist_start"
	suggestionsResult, citationsResult := ExecuteSpecialistAgent(vitalsResult, rawText)
	eventChan <- "specialist_data:" + suggestionsResult
	eventChan <- "citations_data:" + citationsResult

	err = database.SaveAnalysis(filePath, vitalsResult, suggestionsResult, citationsResult)
	if err != nil {
		fmt.Printf("Failed to save to Postgres: %v\n", err)
	}

	return &AgentResult{
		Vitals:      vitalsResult,
		Suggestions: suggestionsResult,
		Citations:   citationsResult,
	}, nil
}

func ExecuteScribeAgent(text string) string {
	prompt := fmt.Sprintf(`You are an expert Clinical Scribe. Extract only the medical vitals (e.g., Blood Pressure, Heart Rate, SpO2, Temperature) from the following patient text. Format your response as a clean, bulleted list. Do not include patient names to maintain PII privacy. Do not include introductory text, just the list.
	
Patient Text:
%s`, text)

	return callOllama(prompt)
}

func ExecuteSpecialistAgent(vitals, fullText string) (string, string) {
	prompt := fmt.Sprintf(`You are a Medical Specialist AI. Based on the following extracted vitals and patient text, suggest 2 or 3 next best actions. Be concise. Do not include introductory text.
	
Vitals:
%s

Patient Text:
%s`, vitals, fullText)

	suggestions := callOllama(prompt)

	citations, err := SearchCitations(suggestions)
	if err != nil || citations == "" {
		citations = "Could not locate exact match in document."
	}

	return suggestions, citations
}