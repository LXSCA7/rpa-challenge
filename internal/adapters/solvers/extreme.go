package solvers

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/LXSCA7/rpa-challenge/internal/core/ports"
	"github.com/gorilla/websocket"
)

type ExtremeChallengeSolverAdapter struct {
	client      *http.Client
	baseURL     string
	verifyURL   string
	completeURL string
	wsURL       string
	user        string
	pass        string
}

const extremeKeySecret = "extreme_secret_key"

func NewExtremeHttpAdapter(client *http.Client, url, wsURL, verifyURL, completeURL, user, pass string) *ExtremeChallengeSolverAdapter {
	return &ExtremeChallengeSolverAdapter{
		client:      client,
		baseURL:     url,
		verifyURL:   verifyURL,
		completeURL: completeURL,
		wsURL:       wsURL,
		user:        user,
		pass:        pass,
	}
}

var _ ports.ChallengeSolver = (*ExtremeChallengeSolverAdapter)(nil)

func (e *ExtremeChallengeSolverAdapter) GetName() string {
	return "Extreme"
}

type InitResponse struct {
	Success   bool   `json:"success"`
	SessionId string `json:"session_id"`
	WsTicket  string `json:"ws_ticket"`
	Message   string `json:"message"`
}

type PowResult struct {
	Success           bool   `json:"success"`
	IntermediateToken string `json:"intermediate_token"`
}

type VerifyTokenResponse struct {
	Success          bool   `json:"success"`
	EncryptedPayload string `json:"encrypted_payload"`
	Encryption       string `json:"encryption"`
	KeyDerivation    string `json:"key_derivation"`
	Message          string `json:"message"`
}

type CompleteResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Token     string `json:"token"`
	Level     string `json:"level"`
	ElapsedMs int    `json:"elapsed_ms"`
	ProofHash string `json:"proof_hash"`
}

func (e *ExtremeChallengeSolverAdapter) Solve() (string, string, error) {
	initResponse, err := e.loginStep1()
	if err != nil {
		return "", "", err
	}

	powResult, err := e.loginStep2(initResponse.WsTicket, initResponse.SessionId)
	if err != nil {
		return "", "", err
	}

	verifyTokenResponse, err := e.loginStep3(powResult.IntermediateToken, initResponse.SessionId)
	if err != nil {
		return "", "", err
	}

	completeResponse, err := e.loginStep4(initResponse.SessionId, verifyTokenResponse.EncryptedPayload)
	if err != nil {
		return "", "", err
	}

	elapsed := strconv.Itoa(completeResponse.ElapsedMs)
	return completeResponse.ProofHash, elapsed, nil
}

func (e *ExtremeChallengeSolverAdapter) loginStep1() (*InitResponse, error) {
	req, _ := http.NewRequest("POST", e.baseURL, nil)

	resp, err := e.client.Do(req)
	if err != nil {
		return &InitResponse{}, err
	}
	defer resp.Body.Close()

	var initResponse InitResponse
	err = json.NewDecoder(resp.Body).Decode(&initResponse)
	if err != nil {
		return &InitResponse{}, err
	}

	return &initResponse, nil
}

func (e *ExtremeChallengeSolverAdapter) loginStep2(ticket, sessionID string) (*PowResult, error) {
	wsURL := fmt.Sprintf("%s?ticket=%s&session_id=%s", e.wsURL, ticket, sessionID)

	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	conn, resp, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return &PowResult{}, err
	}
	defer conn.Close()
	_ = resp

	var challenge struct {
		Type       string `json:"type"`
		Prefix     string `json:"prefix"`
		Difficulty int    `json:"difficulty"`
	}

	err = conn.ReadJSON(&challenge)
	if err != nil {
		return &PowResult{}, err
	}

	nonce := solvePoW(challenge.Difficulty, challenge.Prefix)
	nonceJson := map[string]string{
		"nonce": nonce,
	}

	if err = conn.WriteJSON(nonceJson); err != nil {
		return &PowResult{}, err
	}

	var powResult PowResult

	if err = conn.ReadJSON(&powResult); err != nil {
		return &PowResult{}, err
	}

	return &powResult, nil
}

func (e *ExtremeChallengeSolverAdapter) loginStep3(intermediateToken, sessionID string) (*VerifyTokenResponse, error) {
	payload := map[string]string{
		"intermediate_token": intermediateToken,
		"session_id":         sessionID,
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return &VerifyTokenResponse{}, err
	}

	req, err := http.NewRequest("POST", e.verifyURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return &VerifyTokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return &VerifyTokenResponse{}, err
	}
	defer resp.Body.Close()

	var verifyTokenResponse VerifyTokenResponse
	if err = json.NewDecoder(resp.Body).Decode(&verifyTokenResponse); err != nil {
		return &VerifyTokenResponse{}, err
	}

	return &verifyTokenResponse, nil
}

func (e *ExtremeChallengeSolverAdapter) loginStep4(sessionID, encryptedPayload string) (*CompleteResponse, error) {
	baseString := sessionID + extremeKeySecret
	hashBytes := sha256.Sum256([]byte(baseString))

	keyRaw := hashBytes[:]
	otp, err := decrypt(encryptedPayload, keyRaw)
	if err != nil {
		return &CompleteResponse{}, err
	}
	payload := map[string]string{
		"otp":        otp,
		"username":   e.user,
		"password":   e.pass,
		"session_id": sessionID,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return &CompleteResponse{}, err
	}

	req, err := http.NewRequest("POST", e.completeURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return &CompleteResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return &CompleteResponse{}, err
	}
	defer resp.Body.Close()

	var completeResponse CompleteResponse
	if err = json.NewDecoder(resp.Body).Decode(&completeResponse); err != nil {
		return &CompleteResponse{}, err
	}

	return &completeResponse, nil
}

func solvePoW(difficult int, prefix string) string {
	target := strings.Repeat("0", difficult)
	var nonce int64 = 0

	for {
		nonceStr := strconv.FormatInt(nonce, 10)

		data := prefix + nonceStr
		hash := sha256.Sum256([]byte(data))
		hashHex := hex.EncodeToString(hash[:])

		if strings.HasPrefix(hashHex, target) {
			return nonceStr
		}

		nonce++
	}
}

func decrypt(payload string, key []byte) (string, error) {
	parts := strings.Split(payload, ":")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid payload")
	}

	iv, err := hex.DecodeString(parts[0])
	if err != nil {
		return "", err
	}
	ciphertext, err := hex.DecodeString(parts[1])
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ciphertext, ciphertext)

	paddingLen := int(ciphertext[len(ciphertext)-1])
	if paddingLen < 1 || paddingLen > aes.BlockSize {
		return "", fmt.Errorf("padding PKCS7 invalid")
	}

	for i := len(ciphertext) - paddingLen; i < len(ciphertext); i++ {
		if int(ciphertext[i]) != paddingLen {
			return "", fmt.Errorf("padding PKCS7 invalid")
		}
	}

	plaintext := ciphertext[:len(ciphertext)-paddingLen]

	var decryptedJSON struct {
		Otp  string `json:"otp"`
		Hint string `json:"hint"`
	}
	if err := json.Unmarshal([]byte(plaintext), &decryptedJSON); err != nil {
		return "", err
	}
	return decryptedJSON.Otp, nil
}
