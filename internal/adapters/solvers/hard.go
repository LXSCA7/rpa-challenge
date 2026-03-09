package solvers

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/LXSCA7/rpa-challenge/internal/core/ports"
)

const secret = "rpa_hard_challenge_2026"

type HardChallengeSolverAdapter struct {
	client  *http.Client
	baseURL string
	user    string
	pass    string
}

type Payload struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Challenge string `json:"challenge"`
	Timestamp string `json:"timestamp"`
	Nonce     string `json:"nonce"`
}

var result struct {
	Message    string `json:"message"`
	TTLSeconds string `json:"ttl_seconds"`
	AuthToken  string `json:"auth_token"`
	Redirect   string `json:"redirect"`
}

var _ ports.ChallengeSolver = (*HardChallengeSolverAdapter)(nil)

func NewHardHttpAdapter(client *http.Client, url, user, pass string) *HardChallengeSolverAdapter {
	return &HardChallengeSolverAdapter{
		client:  client,
		baseURL: url,
		user:    user,
		pass:    pass,
	}
}

func (h *HardChallengeSolverAdapter) GetName() string {
	return "Hard"
}

func (h *HardChallengeSolverAdapter) Solve() (string, string, error) {
	if err := h.loginStep1(); err != nil {
		return "", "", err
	}
	fmt.Printf("  auth token redirect: %s\n", result.AuthToken)
	resp, err := h.client.Get(result.Redirect)
	if err != nil {
		return "", "", err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	htmlContent := string(body)

	reToken := regexp.MustCompile(`(?i)<strong>Token:</strong>\s*<code>(.*?)</code>`)
	matchesToken := reToken.FindStringSubmatch(htmlContent)

	reTime := regexp.MustCompile(`(?i)<strong>Tempo total:</strong>\s*<code>(.*?)</code>`)
	matchesTime := reTime.FindStringSubmatch(htmlContent)

	if len(matchesToken) < 2 {
		return "", "", fmt.Errorf("falha ao extrair o token do HTML final")
	}

	finalToken := matchesToken[1]

	totalTime := "N/A"
	if len(matchesTime) >= 2 {
		totalTime = matchesTime[1]
	}

	return finalToken, totalTime, nil
}

func (h *HardChallengeSolverAdapter) loginStep1() error {
	payload := h.generateChallenge()
	jsonBytes, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", h.baseURL, bytes.NewBuffer(jsonBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf("falha no request: %w", err)
	}
	defer resp.Body.Close()

	json.NewDecoder(resp.Body).Decode(&result)

	return nil
}

func (h *HardChallengeSolverAdapter) generateChallenge() Payload {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	nonce := fmt.Sprintf("%016x", rand.Int63())
	hash := sha256.Sum256([]byte(timestamp + nonce + secret))
	challenge := fmt.Sprintf("%x", hash)

	payload := Payload{
		Username:  h.user,
		Password:  h.pass,
		Timestamp: timestamp,
		Nonce:     nonce,
		Challenge: challenge,
	}

	return payload
}
