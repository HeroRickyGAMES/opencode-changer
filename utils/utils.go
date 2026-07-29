package utils

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Color constants for terminal output
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorCyan   = "\033[36m"
	ColorBold   = "\033[1m"
)

// GetPublicIP fetches the current public IP address
func GetPublicIP() (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://api.ipify.org?format=text")
	if err != nil {
		// Fallback
		resp, err = client.Get("https://ifconfig.me/ip")
		if err != nil {
			return "", fmt.Errorf("não foi possível obter IP público: %v", err)
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(body)), nil
}

// CheckCommand checks if a command exists in PATH
func CheckCommand(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// RunCommand runs a command and returns output
func RunCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// RunCommandAsRoot runs a command with sudo
func RunCommandAsRoot(name string, args ...string) (string, error) {
	sudoArgs := append([]string{name}, args...)
	return RunCommand("sudo", sudoArgs...)
}

// IsLinux checks if running on Linux
func IsLinux() bool {
	return runtime.GOOS == "linux"
}

// PrintBanner shows the tool banner
func PrintBanner() {
	fmt.Println(ColorCyan + `  ╔═══════════════════════════════════════╗`)
	fmt.Println(`  ║    🔄 OpenCode Changer v1.0          ║`)
	fmt.Println(`  ║    Bypass rate limits trocando IP    ║`)
	fmt.Println(`  ╚═══════════════════════════════════════╝` + ColorReset)
	fmt.Println()
}

// PrintIPInfo shows IP information
func PrintIPInfo(label, ip string) {
	fmt.Printf("  %s %sIP:%s %s%s%s\n",
		ColorBold, ColorCyan, ColorReset,
		ColorGreen, ip, ColorReset)
}

// PrintSuccess shows a success message
func PrintSuccess(msg string) {
	fmt.Printf("  %s✓%s %s\n", ColorGreen, ColorReset, msg)
}

// PrintError shows an error message
func PrintError(msg string) {
	fmt.Printf("  %s✗%s %s\n", ColorRed, ColorReset, msg)
}

// PrintInfo shows an info message
func PrintInfo(msg string) {
	fmt.Printf("  %sℹ%s %s\n", ColorYellow, ColorReset, msg)
}

// PrintStep shows a step message
func PrintStep(step, total int, msg string) {
	fmt.Printf("  %s[%d/%d]%s %s\n", ColorBlue, step, total, ColorReset, msg)
}

// GetActiveInterface finds the active network interface
func GetActiveInterface() (string, error) {
	// Try ip route first
	output, err := RunCommand("ip", "route", "show", "default")
	if err != nil {
		return "", fmt.Errorf("não foi possível encontrar interface ativa: %v", err)
	}

	// Parse output like "default via 192.168.1.1 dev wlp2s0 proto dhcp metric 600"
	parts := strings.Fields(output)
	for i, part := range parts {
		if part == "dev" && i+1 < len(parts) {
			return parts[i+1], nil
		}
	}
	return "", fmt.Errorf("interface não encontrada na rota padrão")
}

// ConfigureOpenCodeProxy prints instructions for setting proxy env vars for OpenCode
func ConfigureOpenCodeProxy(proxyURL string) {
	shell := os.Getenv("SHELL")
	var shellConfig string

	if strings.Contains(shell, "zsh") {
		shellConfig = "$HOME/.zshrc"
	} else if strings.Contains(shell, "bash") {
		shellConfig = "$HOME/.bashrc"
	} else {
		shellConfig = "$HOME/.profile"
	}

	proxyLine := fmt.Sprintf("\nexport HTTPS_PROXY=%s\nexport HTTP_PROXY=%s\nexport NO_PROXY=localhost,127.0.0.1,::1\n",
		proxyURL, proxyURL)

	fmt.Printf("\n  Para configurar o proxy no OpenCode permanentemente, adicione ao %s:\n", shellConfig)
	fmt.Printf("  %s%s%s\n", ColorYellow, proxyLine, ColorReset)
	fmt.Println("  Ou exporte as variáveis na sessão atual do terminal:")
	fmt.Printf("  %sexport HTTPS_PROXY=%s%s\n", ColorGreen, proxyURL, ColorReset)
	fmt.Printf("  %sexport NO_PROXY=localhost,127.0.0.1%s\n", ColorGreen, ColorReset)
}

// CheckOpenCodeInstalled checks if opencode CLI is installed
func CheckOpenCodeInstalled() (string, bool) {
	paths := []string{"opencode", "npx"}
	for _, p := range paths {
		if CheckCommand(p) {
			return p, true
		}
	}
	return "", false
}

// SplitLines splits a string into lines
func SplitLines(s string) []string {
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// SplitByChar splits a string by a character
func SplitByChar(s string, c rune) []string {
	return strings.Split(s, string(c))
}
