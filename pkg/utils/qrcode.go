package utils

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"math/big"
	"strings"
	"time"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

// QRCodeData represents QR code data structure
type QRCodeData struct {
	Type      string                 `json:"type"`      // user, team, challenge, booking
	ID        uint                   `json:"id"`
	Username  string                 `json:"username,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp int64                  `json:"timestamp"`
}

// GenerateQRCode generates a QR code with company logo
func GenerateQRCode(data QRCodeData, size int, logoPath string) (string, string, error) {
	// Convert data to JSON string
	jsonData, err := data.ToJSON()
	if err != nil {
		return "", "", fmt.Errorf("failed to convert data to JSON: %w", err)
	}

	// Generate QR code
	qrCode, err := qr.Encode(jsonData, qr.M, qr.Auto)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Scale QR code to desired size
	qrCode, err = barcode.Scale(qrCode, size, size)
	if err != nil {
		return "", "", fmt.Errorf("failed to scale QR code: %w", err)
	}

	// Convert to image
	qrImage := qrCode

	// Add logo if provided
	if logoPath != "" {
		qrImage, err = addLogoToQRCode(qrImage, logoPath, size)
		if err != nil {
			return "", "", fmt.Errorf("failed to add logo to QR code: %w", err)
		}
	}

	// Convert to base64
	base64Image, err := imageToBase64(qrImage)
	if err != nil {
		return "", "", fmt.Errorf("failed to convert image to base64: %w", err)
	}

	return jsonData, base64Image, nil
}

// GenerateUserQRCode generates a QR code for user profile
func GenerateUserQRCode(baseURL string, userID uint, username string, companyLogoPath string) (string, string, error) {
	data := QRCodeData{
		Type:      "user",
		ID:        userID,
		Username:  username,
		Data: map[string]interface{}{
			"profile_url": fmt.Sprintf("%s/profile/%s", strings.TrimRight(baseURL, "/"), username),
		},
		Timestamp: getCurrentTimestamp(),
	}

	return GenerateQRCode(data, 256, companyLogoPath)
}

// GenerateTeamQRCode generates a QR code for team
func GenerateTeamQRCode(baseURL string, teamID uint, teamName string, companyLogoPath string) (string, string, error) {
	data := QRCodeData{
		Type:     "team",
		ID:       teamID,
		Username: teamName,
		Data: map[string]interface{}{
			"team_url": fmt.Sprintf("%s/team/%d", strings.TrimRight(baseURL, "/"), teamID),
		},
		Timestamp: getCurrentTimestamp(),
	}

	return GenerateQRCode(data, 256, companyLogoPath)
}

// GenerateChallengeQRCode generates a QR code for challenge
func GenerateChallengeQRCode(baseURL string, challengeID uint, challengeTitle string, companyLogoPath string) (string, string, error) {
	data := QRCodeData{
		Type:     "challenge",
		ID:       challengeID,
		Username: challengeTitle,
		Data: map[string]interface{}{
			"challenge_url": fmt.Sprintf("%s/challenge/%d", strings.TrimRight(baseURL, "/"), challengeID),
		},
		Timestamp: getCurrentTimestamp(),
	}

	return GenerateQRCode(data, 256, companyLogoPath)
}

// GenerateBookingQRCode generates a QR code for booking
func GenerateBookingQRCode(baseURL string, bookingID uint, bookingCode string, companyLogoPath string) (string, string, error) {
	data := QRCodeData{
		Type:     "booking",
		ID:       bookingID,
		Username: bookingCode,
		Data: map[string]interface{}{
			"booking_url": fmt.Sprintf("%s/booking/%s", strings.TrimRight(baseURL, "/"), bookingCode),
		},
		Timestamp: getCurrentTimestamp(),
	}

	return GenerateQRCode(data, 256, companyLogoPath)
}

// GenerateVenueQRCode generates a QR code for venue
func GenerateVenueQRCode(baseURL string, venueID uint, venueName string, companyLogoPath string) (string, string, error) {
	data := QRCodeData{
		Type:     "venue",
		ID:       venueID,
		Username: venueName,
		Data: map[string]interface{}{
			"venue_url": fmt.Sprintf("%s/venue/%d", strings.TrimRight(baseURL, "/"), venueID),
		},
		Timestamp: getCurrentTimestamp(),
	}

	return GenerateQRCode(data, 256, companyLogoPath)
}

// addLogoToQRCode adds a company logo to the center of QR code
func addLogoToQRCode(qrImage barcode.Barcode, logoPath string, size int) (barcode.Barcode, error) {
	// For now, return the original QR code
	// In a real implementation, you would:
	// 1. Load the logo image
	// 2. Resize it to appropriate size (usually 1/5 of QR code size)
	// 3. Overlay it on the center of QR code
	// 4. Return the combined image
	
	return qrImage, nil
}

// imageToBase64 converts barcode to base64 string
func imageToBase64(barcode barcode.Barcode) (string, error) {
	var buf bytes.Buffer
	err := png.Encode(&buf, barcode)
	if err != nil {
		return "", err
	}
	
	base64Str := base64.StdEncoding.EncodeToString(buf.Bytes())
	return fmt.Sprintf("data:image/png;base64,%s", base64Str), nil
}

// getCurrentTimestamp returns current timestamp
func getCurrentTimestamp() int64 {
	return time.Now().Unix()
}

// GenerateUniqueUsername generates a unique username based on name
func GenerateUniqueUsername(name string) string {
	// Clean the name
	username := strings.ToLower(strings.ReplaceAll(name, " ", ""))
	username = strings.ReplaceAll(username, "-", "")
	username = strings.ReplaceAll(username, "_", "")
	
	// Remove special characters
	username = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, username)
	
	// Ensure minimum length
	if len(username) < 3 {
		username = username + "user"
	}
	
	// Truncate to maximum length
	if len(username) > 20 {
		username = username[:20]
	}
	
	// Add random suffix if needed
	randomSuffix, _ := rand.Int(rand.Reader, big.NewInt(9999))
	username = fmt.Sprintf("%s%d", username, randomSuffix.Int64())
	
	return username
}

// ValidateUsername validates username format
func ValidateUsername(username string) error {
	if len(username) < 3 || len(username) > 30 {
		return fmt.Errorf("username must be between 3 and 30 characters")
	}
	
	// Check for valid characters
	for _, char := range username {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || 
			 (char >= '0' && char <= '9') || char == '_' || char == '-') {
			return fmt.Errorf("username can only contain letters, numbers, underscores, and hyphens")
		}
	}
	
	// Check if starts with letter or number
	firstChar := rune(username[0])
	if !((firstChar >= 'a' && firstChar <= 'z') || (firstChar >= 'A' && firstChar <= 'Z') || 
		 (firstChar >= '0' && firstChar <= '9')) {
		return fmt.Errorf("username must start with a letter or number")
	}
	
	return nil
}

// GenerateProfileURL generates a unique profile URL
func GenerateProfileURL(username string) string {
	return fmt.Sprintf("https://sporttt.com/profile/%s", username)
}

// ToJSON converts QRCodeData to JSON string
func (q *QRCodeData) ToJSON() (string, error) {
	bytes, err := json.Marshal(q)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
