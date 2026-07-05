package main

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type result struct {
	token  string
	status int
}

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 1, "Número total de requisições")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas")
	token := flag.String("token", "", "Token de acesso enviado em cada requisição (testa a precedência Token > IP)")
	randomTokens := flag.Int("random-tokens", 0, "Gera N tokens aleatórios e distribui as requisições entre eles (testa vários tokens simultâneos)")
	header := flag.String("header", "API_KEY", "Nome do header usado para enviar o token")
	flag.Parse()

	if *url == "" {
		fmt.Fprintln(os.Stderr, "erro: --url é obrigatório")
		os.Exit(1)
	}
	if *requests <= 0 || *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --requests e --concurrency devem ser > 0")
		os.Exit(1)
	}
	if *token != "" && *randomTokens > 0 {
		fmt.Fprintln(os.Stderr, "erro: --token e --random-tokens são mutuamente exclusivos")
		os.Exit(1)
	}

	tokens := buildTokens(*token, *randomTokens)
	if *randomTokens > 0 {
		fmt.Printf("Tokens gerados (%d): %v\n\n", len(tokens), tokens)
	}

	rCh := createFullChannel(*requests)
	close(rCh)
	resultCh := make(chan result, *requests)

	start := time.Now()
	createAndRunJobs(rCh, resultCh, *concurrency, *url, *header, tokens)
	elapsed := time.Since(start)

	close(resultCh)

	createReportAndPrint(resultCh, elapsed)

}

func buildTokens(fixed string, n int) []string {
	if fixed != "" {
		return []string{fixed}
	}
	if n <= 0 {
		return nil
	}

	tokens := make([]string, n)
	for i := range tokens {
		b := make([]byte, 8)
		if _, err := rand.Read(b); err != nil {
			fmt.Fprintf(os.Stderr, "erro ao gerar token aleatório: %v\n", err)
			os.Exit(1)
		}
		tokens[i] = hex.EncodeToString(b)
	}
	return tokens
}

func createReportAndPrint(resultCh chan result, elapsed time.Duration) {

	scMap := make(map[int]int)
	perToken := make(map[string]map[int]int)

	total, ok200, failed := 0, 0, 0
	for r := range resultCh {
		total++
		switch r.status {
		case 200:
			ok200++
		case -1:
			failed++
		default:
			scMap[r.status]++
		}

		if r.token != "" {
			if perToken[r.token] == nil {
				perToken[r.token] = make(map[int]int)
			}
			perToken[r.token][r.status]++
		}
	}
	fmt.Printf("Total de requests: %d\n", total)
	fmt.Printf("Requests com status 200: %d\n", ok200)
	fmt.Printf("Falhas (erro de conexão/timeout): %d\n", failed)
	fmt.Printf("Tempo total: %.2f s\n", elapsed.Seconds())
	fmt.Printf("Throughput: %.2f req/s\n", float64(total)/elapsed.Seconds())

	fmt.Println("Status codes:")
	if ok200 > 0 {
		fmt.Printf("200: %d\n", ok200)
	}
	for key, value := range scMap {

		fmt.Printf("%d: %d\n", key, value)
	}

	// Com mais de um token, mostra cada um sendo limitado de forma independente.
	if len(perToken) > 1 {
		fmt.Println("\nPor token:")
		for _, tok := range slices.Sorted(maps.Keys(perToken)) {
			fmt.Printf("  %s →", tok)
			for _, sc := range slices.Sorted(maps.Keys(perToken[tok])) {
				fmt.Printf(" %d: %d ", sc, perToken[tok][sc])
			}
			fmt.Println()
		}
	}

}

func createAndRunJobs(rCh chan byte, resultCh chan result, concurrency int, url, header string, tokens []string) {

	var wg sync.WaitGroup
	var next atomic.Int64
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        concurrency,
			MaxIdleConnsPerHost: concurrency,
		},
	}

	for range concurrency {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range rCh {
				tok := ""
				if len(tokens) > 0 {
					// Round-robin entre os tokens: distribuição uniforme,
					// cada token deve estourar seu próprio limite.
					tok = tokens[int(next.Add(1)-1)%len(tokens)]
				}
				resultCh <- result{token: tok, status: doRequest(client, url, header, tok)}
			}
		}()
	}
	wg.Wait()
}

func doRequest(client *http.Client, url, header, token string) int {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return -1
	}
	if token != "" {
		req.Header.Set(header, token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return -1
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func createFullChannel(qtd int) chan byte {

	c := make(chan byte, qtd)

	for range qtd {
		c <- 0
	}

	return c
}
