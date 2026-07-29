package proxy

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"opencode-changer/utils"
	"strings"
	"sync"
	"time"
)

// ProxyInfo holds information about a working proxy
type ProxyInfo struct {
	URL       string
	ProxyType string
	Latency   time.Duration
}

var (
	proxyList    []*ProxyInfo
	usedProxies  map[string]bool
	mu           sync.Mutex
	currentIdx   int
	lastFetch    time.Time
	cacheTTL     = 2 * time.Minute
	maxToTest    = 1000
	testTimeout  = 5 * time.Second
)

// FetchAndTestProxies fetches and tests proxies (HTTP/HTTPS only!)
func FetchAndTestProxies() ([]*ProxyInfo, error) {
	proxyURLs, err := fetchFromGithub()
	if err != nil || len(proxyURLs) == 0 {
		return nil, fmt.Errorf("não foi possível obter lista de proxies")
	}

	// Filter: only HTTP/HTTPS proxies
	var httpProxies []string
	for _, p := range proxyURLs {
		if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
			httpProxies = append(httpProxies, p)
		}
	}
	if len(httpProxies) == 0 {
		return nil, fmt.Errorf("nenhum proxy HTTP disponível")
	}

	// Shuffle and limit
	rand.Shuffle(len(httpProxies), func(i, j int) {
		httpProxies[i], httpProxies[j] = httpProxies[j], httpProxies[i]
	})
	if len(httpProxies) > maxToTest {
		httpProxies = httpProxies[:maxToTest]
	}

	utils.PrintInfo(fmt.Sprintf("Testando %d proxies contra opencode.ai...", len(httpProxies)))
	return testProxies(httpProxies), nil
}

// fetchFromGithub fetches proxy lists from GitHub repos
func fetchFromGithub() ([]string, error) {
	urls := []string{
		"https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/http.txt",
		"https://raw.githubusercontent.com/ShiftyTR/Proxy-List/master/http.txt",
		"https://raw.githubusercontent.com/UptimerBot/proxy-list/main/http.txt",
		"https://raw.githubusercontent.com/MuRongDeHei/ProxyNode/main/http.txt",
		"https://raw.githubusercontent.com/vakhov/fresh-proxy-list/master/http.txt",
		"https://raw.githubusercontent.com/mertguvencli/http-proxy-list/main/proxy-list.txt",
	}

	client := &http.Client{Timeout: 10 * time.Second}
	var allProxies []string

	for _, sourceURL := range urls {
		resp, err := client.Get(sourceURL)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				allProxies = append(allProxies, "http://"+line)
			}
		}
	}
	if len(allProxies) == 0 {
		return nil, fmt.Errorf("nenhum proxy encontrado")
	}
	return allProxies, nil
}

// testProxies tests a list of proxy URLs concurrently
func testProxies(proxyURLs []string) []*ProxyInfo {
	type result struct {
		info *ProxyInfo
	}

	results := make(chan result, len(proxyURLs))
	var wg sync.WaitGroup
	maxConcurrent := 100
	sem := make(chan struct{}, maxConcurrent)

	for _, proxyURL := range proxyURLs {
		if strings.HasPrefix(proxyURL, "socks5://") || strings.HasPrefix(proxyURL, "socks4://") {
			continue
		}

		wg.Add(1)
		go func(p string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			start := time.Now()
			if testProxy(p) {
				results <- result{&ProxyInfo{
					URL:       p,
					ProxyType: "http",
					Latency:   time.Since(start),
				}}
			}
		}(proxyURL)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var working []*ProxyInfo
	for r := range results {
		working = append(working, r.info)
	}
	return working
}

// testProxy tests if a proxy can reach OpenCode servers
func testProxy(proxyURL string) bool {
	proxyURI, err := url.Parse(proxyURL)
	if err != nil {
		return false
	}

	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURI)},
		Timeout:   testTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Get("https://opencode.ai")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

// GetRandomProxy returns next UNUSED proxy (roda entre os cacheados sem re-testar)
func GetRandomProxy() (*ProxyInfo, error) {
	mu.Lock()
	// Check cache first
	if len(proxyList) > 0 && time.Since(lastFetch) < cacheTTL {
		// Find an unused proxy
		if usedProxies == nil {
			usedProxies = make(map[string]bool)
		}
		for offset := 0; offset < len(proxyList); offset++ {
			idx := (currentIdx + offset) % len(proxyList)
			p := proxyList[idx]
			if !usedProxies[p.URL] {
				usedProxies[p.URL] = true
				currentIdx = (idx + 1) % len(proxyList)
				remaining := len(proxyList) - len(usedProxies)
				mu.Unlock()
				utils.PrintSuccess(fmt.Sprintf("Proxy do cache: %s (%s) — restam %d não usados",
					p.URL, p.Latency, remaining))
				return p, nil
			}
		}
		// All used — force refresh
		utils.PrintInfo("⚠️  Todos os proxies em cache já foram usados. Buscando novos...")
		proxyList = nil
		lastFetch = time.Time{}
	}
	mu.Unlock()

	// Fetch fresh proxies
	proxies, err := FetchAndTestProxies()
	if err != nil {
		return nil, err
	}
	if len(proxies) == 0 {
		return nil, fmt.Errorf("nenhum proxy HTTP funcionando encontrado")
	}

	// Sort by latency (fastest first)
	for i := 0; i < len(proxies); i++ {
		for j := i + 1; j < len(proxies); j++ {
			if proxies[j].Latency < proxies[i].Latency {
				proxies[i], proxies[j] = proxies[j], proxies[i]
			}
		}
	}

	mu.Lock()
	proxyList = proxies
	lastFetch = time.Now()
	currentIdx = 1 // next starts at index 1
	usedProxies = make(map[string]bool)
	usedProxies[proxies[0].URL] = true
	count := len(proxies)
	mu.Unlock()

	utils.PrintSuccess(fmt.Sprintf("%d proxies funcionam com OpenCode! Usando #1. Restam %d no cache p/ próximas execuções.",
		count, count-1))
	return proxies[0], nil
}
