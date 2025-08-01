package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Authenticate checks the validity of the license and returns true if valid, false otherwise.
func Authenticate() bool {
	// Load the configuration
	config, err := LoadConfig("assets/config.json")
	if err != nil {
		log.Printf("Failed to load authentication configuration: %v", err)
		return false
	}

	// Retrieve the license from the configuration
	license := config.License

	// Send the authentication request
	resp, err := http.Get("http://45.131.65.143/cnc/1.php?action=authentication&license=" + license)
	if err != nil {
		log.Printf("Error validating license: %v", err)
		return false
	}
	defer resp.Body.Close()

	// Ensure the response status is OK
	if resp.StatusCode != http.StatusOK {
		log.Printf("Received non-OK response: %v", resp.StatusCode)
		return false
	}

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return false
	}

	// Define the License struct for JSON parsing
	type License struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Test    string `json:"license"`
		Data    struct {
			LicenseKey  string `json:"license_key"`
			ExpiryDate  string `json:"expirydate"`
			Banned      int    `json:"banned"`
			Description string `json:"description"`
		} `json:"data"`
	}

	// Parse the JSON response
	var licenseData License
	err = json.Unmarshal(body, &licenseData)
	if err != nil {
		log.Printf("Error parsing response body: %v", err)
		return false
	}

	// Handle error status in response
	if licenseData.Status == "error" {
		_, err = http.Get("http://45.131.65.143/cnc/1.php?action=send_log&message=login.error&license=" + license)
		if err != nil {
			log.Printf("Error sending log for error: %v", err)
		}
		log.Printf("Error: %s", licenseData.Message)
		log.Printf("License key: %s", licenseData.Test)
		return false
	}

	// Parse the expiry date and calculate remaining time
	expiryDate, err := time.Parse("2006-01-02", licenseData.Data.ExpiryDate)
	if err != nil {
		log.Printf("Error parsing expiry date: %v", err)
		return false
	}

	now := time.Now()
	duration := expiryDate.Sub(now)
	days := int(duration.Hours()) / 24
	hours := int(duration.Hours()) % 24

	// Log the expiry status
	if days <= 7 {
		// Expiry warning (7 days or less)
		log.Printf("\033[31mLicense will expire in %d days, %d hours. Please renew your license.\033[0m", days, hours)
	} else {
		// Expiry confirmation (more than 7 days)
		log.Printf("\033[32mSuccessfully validated license. Expires in: %d days, %d hours\033[0m", days, hours)
	}

	// Send success log
	_, err = http.Get("http://45.131.65.143/cnc/1.php?action=send_log&message=login.success&license=" + license)
	if err != nil {
		log.Printf("Error sending log for success: %v", err)
	}

	return true
}

// GetPublicIP retrieves the public IP address of the server.
func GetPublicIP() (string, error) {
	// Query an external service to get the public IP address
	resp, err := http.Get("http://checkip.amazonaws.com")
	if err != nil {
		return "", fmt.Errorf("failed to get public IP: %v", err)
	}
	defer resp.Body.Close()

	// Ensure the response status is OK
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("received non-OK response when retrieving IP: %v", resp.StatusCode)
	}

	// Read the response body (IP address)
	ip, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read public IP response: %v", err)
	}

	// Return the IP address as a string
	return string(ip), nil
}
