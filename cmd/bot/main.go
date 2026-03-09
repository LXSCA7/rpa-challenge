package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"time"

	"github.com/LXSCA7/rpa-challenge/internal/adapters/solvers"
	"github.com/LXSCA7/rpa-challenge/internal/core/ports"
	"software.sslmate.com/src/go-pkcs12"
)

func createMTLSClient(pfxPath, pfxPassword, caPath string) (*http.Client, error) {
	pfxData, err := os.ReadFile(pfxPath)
	if err != nil {
		return nil, err
	}

	privateKey, certificate, _, err := pkcs12.DecodeChain(pfxData, pfxPassword)
	if err != nil {
		return nil, err
	}

	clientCert := tls.Certificate{
		Certificate: [][]byte{certificate.Raw},
		PrivateKey:  privateKey,
	}

	caData, err := os.ReadFile(caPath)
	if err != nil {
		return nil, err
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caData)

	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{clientCert},
		RootCAs:            caCertPool,
		InsecureSkipVerify: true,
	}

	jar, _ := cookiejar.New(nil)

	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
		Jar: jar,
	}, nil
}

func main() {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}

	hardClient, err := createMTLSClient("./client.pfx", "test123", "./ca.crt")
	if err != nil {
		panic(err)
	}

	extremeClient, err := createMTLSClient("./client.pfx", "test123", "./ca.crt")
	if err != nil {
		panic(err)
	}
	_ = extremeClient

	challenges := []ports.ChallengeSolver{
		solvers.NewEasyHttpAdapter(client, "https://localhost:3000/api/easy/login", "admin", "rpa@2026!"),
		solvers.NewHardHttpAdapter(hardClient, "https://localhost:3000/api/hard/login", "operator", "cert#Secure2026"),
		solvers.NewExtremeHttpAdapter(
			extremeClient,
			"https://localhost:3000/api/extreme/init",
			"wss://localhost:3000/ws",
			"https://localhost:3000/api/extreme/verify-token",
			"https://localhost:3000/api/extreme/complete",
			"root",
			"h4ck3r@Pr00f!",
		),
	}

	fmt.Println("doc9 rpa challenge")
	fmt.Println("---------------------------------------")

	for _, s := range challenges {
		fmt.Println(s.GetName())
		start := time.Now()
		token, timeElapsed, err := s.Solve()
		elapsed := time.Since(start)

		if err != nil {
			fmt.Printf("%s fail: %v\n", s.GetName(), err)
			continue
		}

		fmt.Printf("  Token: %s\n  time (go): %v\n  time (page): %s\n\n", token, elapsed, timeElapsed)
	}
}
