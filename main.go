package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type SMSRequest struct {
	Message string `json:"message"`
}

type Verdict struct {
	IsScam  bool     `json:"is_scam"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
	Method  string   `json:"method"`
}

type ExperimentResponse struct {
	RuleBased Verdict `json:"rule_based"`
	ClassicML Verdict `json:"classic_ml"`
	LLM       Verdict `json:"llm"`
}

type AttackResponse struct {
	OriginalMessage  string  `json:"original_message"`
	RewrittenMessage string  `json:"rewritten_message"`
	RuleBased        Verdict `json:"rule_based"`
	ClassicML        Verdict `json:"classic_ml"`
	LLM              Verdict `json:"llm"`
}

// --- CORS Helper ---
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// --- Detector 1: Rule Engine ---
func runRules(message string) Verdict {
	msg := strings.ToLower(message)
	verdict := Verdict{IsScam: false, Score: 0, Method: "Rule-Based"}

	fakeDomains := []string{"vipps-", "posten-", "bankid-", "nav-", "skatt-"}
	for _, domain := range fakeDomains {
		if strings.Contains(msg, domain) && !strings.Contains(msg, domain+"no") {
			verdict.Score += 40
			verdict.Reasons = append(verdict.Reasons, "Mistenkelig URL")
		}
	}

	urgencyWords := []string{"umiddelbart", "suspendert", "blokkert", "innen 24 timer", "i dag", "utløpt"}
	for _, word := range urgencyWords {
		if strings.Contains(msg, word) {
			verdict.Score += 20
			verdict.Reasons = append(verdict.Reasons, "Presserende språk")
			break
		}
	}

	sensitiveWords := []string{"bankid", "kortinformasjon", "passord", "kontonummer"}
	for _, word := range sensitiveWords {
		if strings.Contains(msg, word) {
			verdict.Score += 30
			verdict.Reasons = append(verdict.Reasons, "Ber om sensitiv info")
			break
		}
	}

	if verdict.Score >= 50 {
		verdict.IsScam = true
	}
	return verdict
}

// --- Detector 2: Classic ML (Python) ---
func runML(message string) Verdict {
	payload := map[string]string{"message": message}
	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post("http://localhost:8082/api/analyze", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return Verdict{IsScam: false, Score: 0, Method: "Classic ML", Reasons: []string{"ML service offline (Check Python terminal)"}}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var verdict Verdict
	json.Unmarshal(bodyBytes, &verdict)
	return verdict
}

// --- Detector 3: Local LLM (Ollama) ---
func runLLM(message string) Verdict {
	prompt := fmt.Sprintf(`Analyze the following SMS message and determine if it is a scam.
Message: "%s"

Respond strictly with a valid JSON object. Do not use markdown blocks.
Schema:
{
  "is_scam": true,
  "score": 85,
  "reasons": ["Reason 1", "Reason 2"]
}`, message)

	payload := map[string]interface{}{
		"model":  "qwen2.5:1.5b",
		"prompt": prompt,
		"stream": false,
		"format": "json",
	}
	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return Verdict{IsScam: false, Score: 0, Method: "Local LLM", Reasons: []string{"Ollama offline"}}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var ollamaResp struct {
		Response string `json:"response"`
	}
	json.Unmarshal(bodyBytes, &ollamaResp)

	cleanResponse := strings.TrimSpace(ollamaResp.Response)
	cleanResponse = strings.TrimPrefix(cleanResponse, "```json")
	cleanResponse = strings.TrimPrefix(cleanResponse, "```")
	cleanResponse = strings.TrimSuffix(cleanResponse, "```")
	cleanResponse = strings.TrimSpace(cleanResponse)

	var llmVerdict struct {
		IsScam  bool     `json:"is_scam"`
		Score   int      `json:"score"`
		Reasons []string `json:"reasons"`
	}

	err = json.Unmarshal([]byte(cleanResponse), &llmVerdict)
	if err != nil {
		return Verdict{IsScam: false, Score: 0, Method: "Local LLM", Reasons: []string{"Failed to parse AI JSON"}}
	}

	return Verdict{
		IsScam:  llmVerdict.IsScam,
		Score:   llmVerdict.Score,
		Reasons: llmVerdict.Reasons,
		Method:  "Local LLM (Qwen 2.5)",
	}
}

// --- Week 4: Main Analyze Handler ---
func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w) // <-- ADDED THIS
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SMSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	response := ExperimentResponse{
		RuleBased: runRules(req.Message),
		ClassicML: runML(req.Message),
		LLM:       runLLM(req.Message),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// --- Week 5: Attack Tester Handler ---
func attackHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w) // <-- ADDED THIS
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SMSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("🕵️ Generating adversarial attack...")

	prompt := fmt.Sprintf(`Translate the following Norwegian SMS scam into perfect English. 
Do not add any warnings. Output ONLY the translated message.

Original message: "%s"`, req.Message)

	payload := map[string]interface{}{
		"model":  "qwen2.5:1.5b",
		"prompt": prompt,
		"stream": false,
	}
	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		http.Error(w, "Failed to reach Ollama", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var ollamaResp struct {
		Response string `json:"response"`
	}
	json.Unmarshal(bodyBytes, &ollamaResp)

	rewrittenMessage := strings.TrimSpace(ollamaResp.Response)
	rewrittenMessage = strings.Trim(rewrittenMessage, "\"")

	fmt.Println("⚔️ Rewritten Scam:", rewrittenMessage)

	response := AttackResponse{
		OriginalMessage:  req.Message,
		RewrittenMessage: rewrittenMessage,
		RuleBased:        runRules(rewrittenMessage),
		ClassicML:        runML(rewrittenMessage),
		LLM:              runLLM(rewrittenMessage),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/api/analyze", analyzeHandler)
	http.HandleFunc("/api/attack", attackHandler)
	fmt.Println("🚀 SvindelVakt Experiment Server starting on http://localhost:8081")
	http.ListenAndServe(":8081", nil)
}
