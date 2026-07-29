package vpn

import (
	"fmt"
	"opencode-changer/utils"
	"strings"
	"time"
)

// VPNInfo holds information about a detected VPN service
type VPNInfo struct {
	ServiceName string // systemd service name (e.g. "ftec-vpn")
	Interface   string // network interface (e.g. "tun0")
	Description string // human-readable name
}

// DetectVPN tries to find the active VPN service
func DetectVPN() (*VPNInfo, error) {
	// Check for tun/tap interfaces
	output, err := utils.RunCommand("ip", "addr", "show")
	if err != nil {
		return nil, fmt.Errorf("não foi possível listar interfaces: %v", err)
	}

	iface := ""
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "tun") || strings.Contains(trimmed, "tap") {
			// Extract interface name (format: "9: tun0: <...>")
			parts := strings.Split(trimmed, ":")
			if len(parts) >= 2 {
				ifName := strings.TrimSpace(parts[1])
				if ifName != "" && (strings.HasPrefix(ifName, "tun") || strings.HasPrefix(ifName, "tap")) {
					iface = ifName
					break
				}
			}
		}
	}

	if iface == "" {
		return nil, fmt.Errorf("nenhuma interface VPN (tun/tap) encontrada")
	}

	// Try to find the systemd service name
	serviceName := findVPNService()

	desc := "VPN"
	if serviceName != "" {
		desc = strings.TrimSuffix(serviceName, ".service")
	}

	return &VPNInfo{
		ServiceName: serviceName,
		Interface:   iface,
		Description: desc,
	}, nil
}

// findVPNService searches for active VPN-related systemd services
func findVPNService() string {
	// Common VPN service names to check
	services := []string{
		"ftec-vpn",
		"openvpn",
		"openvpn-client",
		"wireguard",
		"vpngate",
		"protonvpn",
		"mullvad",
	}

	// Check with systemctl
	for _, svc := range services {
		output, err := utils.RunCommand("systemctl", "is-active", svc+".service")
		if err == nil && strings.TrimSpace(output) == "active" {
			return svc + ".service"
		}
	}

	// Fallback: list all active services and grep for vpn
	output, err := utils.RunCommand("systemctl", "list-units", "--type=service", "--state=running", "--no-legend")
	if err != nil {
		return ""
	}

	for _, line := range strings.Split(output, "\n") {
		parts := strings.Fields(line)
		if len(parts) > 0 {
			name := parts[0]
			if strings.Contains(strings.ToLower(name), "vpn") ||
				strings.Contains(strings.ToLower(name), "openvpn") ||
				strings.Contains(strings.ToLower(name), "wireguard") {
				return name
			}
		}
	}

	return ""
}

// RestartVPN restarts the VPN service to get a new IP
func RestartVPN(vpn *VPNInfo) error {
	if vpn.ServiceName == "" {
		return fmt.Errorf("nome do serviço VPN não identificado")
	}

	utils.PrintInfo(fmt.Sprintf("Reiniciando serviço: %s ...", vpn.ServiceName))

	_, err := utils.RunCommandAsRoot("systemctl", "restart", vpn.ServiceName)
	if err != nil {
		return fmt.Errorf("erro ao reiniciar %s: %v", vpn.ServiceName, err)
	}

	// Wait for VPN to come back up
	utils.PrintInfo("Aguardando VPN reconectar...")
	for i := 0; i < 15; i++ {
		// Check if tun/tap interface is back with an IP
		output, _ := utils.RunCommand("ip", "addr", "show", vpn.Interface)
		if strings.Contains(output, "inet ") {
			// Extract the VPN IP
			for _, line := range strings.Split(output, "\n") {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "inet ") {
					parts := strings.Fields(trimmed)
					if len(parts) >= 2 {
						utils.PrintSuccess(fmt.Sprintf("VPN reconectada! IP local: %s", parts[1]))
					}
					break
				}
			}
			// Give it a moment to establish routes
			time.Sleep(3 * time.Second)
			return nil
		}
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("VPN não reconectou após 30 segundos")
}

// ChangeIPViaVPN restarts the VPN and verifies the connection
func ChangeIPViaVPN() (string, error) {
	utils.PrintStep(1, 4, "Detectando serviço VPN...")

	vpn, err := DetectVPN()
	if err != nil {
		return "", fmt.Errorf("VPN não encontrada: %v", err)
	}
	utils.PrintSuccess(fmt.Sprintf("VPN detectada: %s (interface: %s)", vpn.Description, vpn.Interface))

	// Get current IP before restart
	utils.PrintStep(2, 4, "Verificando IP atual...")
	oldIP, _ := utils.GetPublicIP()
	if oldIP != "" {
		utils.PrintIPInfo("IP Atual", oldIP)
	}

	utils.PrintStep(3, 4, "Reiniciando serviço VPN...")
	err = RestartVPN(vpn)
	if err != nil {
		return "", fmt.Errorf("falha ao reiniciar VPN: %v", err)
	}

	// VPN reiniciou com sucesso! Verifica o IP público (informativo)
	utils.PrintStep(4, 4, "Verificando IP público...")
	newIP, _ := utils.GetPublicIP()
	if newIP != "" {
		if newIP != oldIP {
			utils.PrintSuccess("IP público alterado via VPN!")
			utils.PrintIPInfo("IP Anterior", oldIP)
			utils.PrintIPInfo("Novo IP", newIP)
		} else {
			utils.PrintIPInfo("IP Público", newIP)
			utils.PrintInfo("IP público permaneceu o mesmo (normal em VPN corporativa)")
		}
	}

	// VPN reiniciou com sucesso → considera sucesso!
	utils.PrintSuccess("VPN reiniciada e conectada com sucesso!")
	return newIP, nil
}

// IsAvailable checks if a VPN is currently active
func IsAvailable() bool {
	_, err := DetectVPN()
	return err == nil
}

// CheckSudoVPN checks if we can run sudo for VPN commands
func CheckSudoVPN() bool {
	if !utils.CheckCommand("sudo") {
		return false
	}
	_, err := utils.RunCommand("sudo", "-n", "true")
	return err == nil
}
