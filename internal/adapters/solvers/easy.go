package solvers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/LXSCA7/rpa-challenge/internal/core/ports"
)

type EasyChallengeSolverAdapter struct {
	client  *http.Client
	baseURL string
	user    string
	pass    string
}

var _ ports.ChallengeSolver = (*EasyChallengeSolverAdapter)(nil)

func NewEasyHttpAdapter(client *http.Client, url, user, pass string) *EasyChallengeSolverAdapter {
	return &EasyChallengeSolverAdapter{
		client:  client,
		baseURL: url,
		user:    user,
		pass:    pass,
	}
}

func (e *EasyChallengeSolverAdapter) GetName() string { return "Nível Fácil (HTTP)" }

func (e *EasyChallengeSolverAdapter) Solve() (string, string, error) {
	var payload struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	payload.Username = e.user
	payload.Password = e.pass

	jsonBytes, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", e.baseURL, bytes.NewBuffer(jsonBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("falha no request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Success   bool   `json:"success"`
		Token     string `json:"token"`
		Message   string `json:"message"`
		ElapsedMs int    `json:"elapsed_ms"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	if !result.Success {
		return "", "", fmt.Errorf("falha no login: %s", result.Message)
	}

	timeElapsed := strconv.Itoa(result.ElapsedMs)

	return result.Token, timeElapsed, nil
}
