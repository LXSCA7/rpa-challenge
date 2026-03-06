package main

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	"github.com/LXSCA7/rpa-challenge/internal/adapters/solvers"
	"github.com/LXSCA7/rpa-challenge/internal/core/ports"
)

func main() {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}

	challenges := []ports.ChallengeSolver{
		solvers.NewEasyHttpAdapter(client, "https://localhost:3000/api/easy/login", "admin", "rpa@2026!"),
	}

	fmt.Println("doc9 rpa challenge")
	fmt.Println("---------------------------------------")

	for _, s := range challenges {
		start := time.Now()
		token, err := s.Solve()
		elapsed := time.Since(start)

		if err != nil {
			fmt.Printf("%s fail: %v\n", s.GetName(), err)
			continue
		}

		fmt.Printf("%s\n   Token: %s\n   time: %v\n", s.GetName(), token, elapsed)
	}
}
