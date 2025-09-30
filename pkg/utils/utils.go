package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares a password with its hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateOTP generates a random 6-digit OTP
func GenerateOTP() string {
	otp := make([]byte, 3)
	rand.Read(otp)
	return fmt.Sprintf("%06d", big.NewInt(0).SetBytes(otp).Int64()%1000000)
}

// GenerateRandomString generates a random string of specified length
func GenerateRandomString(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GenerateUUID generates a random UUID-like string
func GenerateUUID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// ValidatePhone validates phone number format (Indian format)
func ValidatePhone(phone string) bool {
	// Remove all non-digit characters
	phone = regexp.MustCompile(`\D`).ReplaceAllString(phone, "")
	
	// Check if it's a valid Indian mobile number
	pattern := `^[6-9]\d{9}$`
	matched, _ := regexp.MatchString(pattern, phone)
	return matched
}

// ValidatePassword validates password strength
func ValidatePassword(password string) (bool, []string) {
	var errors []string
	
	if len(password) < 8 {
		errors = append(errors, "Password must be at least 8 characters long")
	}
	
	var hasUpper, hasLower, hasNumber, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	
	if !hasUpper {
		errors = append(errors, "Password must contain at least one uppercase letter")
	}
	if !hasLower {
		errors = append(errors, "Password must contain at least one lowercase letter")
	}
	if !hasNumber {
		errors = append(errors, "Password must contain at least one number")
	}
	if !hasSpecial {
		errors = append(errors, "Password must contain at least one special character")
	}
	
	return len(errors) == 0, errors
}

// FormatPhone formats phone number to Indian format
func FormatPhone(phone string) string {
	// Remove all non-digit characters
	phone = regexp.MustCompile(`\D`).ReplaceAllString(phone, "")
	
	// Add country code if not present
	if len(phone) == 10 {
		phone = "+91" + phone
	} else if len(phone) == 12 && phone[:2] == "91" {
		phone = "+" + phone
	}
	
	return phone
}

// SanitizeString removes extra whitespace and converts to lowercase
func SanitizeString(str string) string {
	return strings.ToLower(strings.TrimSpace(str))
}

// TruncateString truncates a string to specified length
func TruncateString(str string, length int) string {
	if len(str) <= length {
		return str
	}
	return str[:length] + "..."
}

// Contains checks if a slice contains a specific string
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// RemoveDuplicates removes duplicate strings from a slice
func RemoveDuplicates(slice []string) []string {
	keys := make(map[string]bool)
	var result []string
	
	for _, item := range slice {
		if !keys[item] {
			keys[item] = true
			result = append(result, item)
		}
	}
	
	return result
}

// GetTimeZone returns timezone for a given city
func GetTimeZone(city string) string {
	timeZones := map[string]string{
		"mumbai":    "Asia/Kolkata",
		"delhi":     "Asia/Kolkata",
		"bangalore": "Asia/Kolkata",
		"chennai":   "Asia/Kolkata",
		"kolkata":   "Asia/Kolkata",
		"hyderabad": "Asia/Kolkata",
		"pune":      "Asia/Kolkata",
		"ahmedabad": "Asia/Kolkata",
		"jaipur":    "Asia/Kolkata",
		"surat":     "Asia/Kolkata",
	}
	
	if tz, exists := timeZones[strings.ToLower(city)]; exists {
		return tz
	}
	
	return "Asia/Kolkata" // Default to Indian timezone
}

// FormatTime formats time to a readable string
func FormatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// FormatDate formats date to a readable string
func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// ParseTime parses time from string
func ParseTime(timeStr string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", timeStr)
}

// ParseDate parses date from string
func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

// IsWeekend checks if a date is weekend
func IsWeekend(date time.Time) bool {
	weekday := date.Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// GetNextWeekday gets the next weekday from a given date
func GetNextWeekday(date time.Time) time.Time {
	for {
		date = date.AddDate(0, 0, 1)
		if !IsWeekend(date) {
			return date
		}
	}
}

// CalculateAge calculates age from birth date
func CalculateAge(birthDate time.Time) int {
	now := time.Now()
	age := now.Year() - birthDate.Year()
	
	// Adjust if birthday hasn't occurred this year
	if now.YearDay() < birthDate.YearDay() {
		age--
	}
	
	return age
}

// GenerateSlug generates a URL-friendly slug from a string
func GenerateSlug(str string) string {
	// Convert to lowercase
	str = strings.ToLower(str)
	
	// Replace spaces with hyphens
	str = strings.ReplaceAll(str, " ", "-")
	
	// Remove special characters except hyphens
	reg := regexp.MustCompile(`[^a-z0-9-]`)
	str = reg.ReplaceAllString(str, "")
	
	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile(`-+`)
	str = reg.ReplaceAllString(str, "-")
	
	// Remove leading and trailing hyphens
	str = strings.Trim(str, "-")
	
	return str
}

// MaskEmail masks email for privacy
func MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	
	username := parts[0]
	domain := parts[1]
	
	if len(username) <= 2 {
		return email
	}
	
	masked := username[:2] + strings.Repeat("*", len(username)-2)
	return masked + "@" + domain
}

// MaskPhone masks phone number for privacy
func MaskPhone(phone string) string {
	if len(phone) < 4 {
		return phone
	}
	
	return phone[:len(phone)-4] + "****"
}

// CalculateDistance calculates distance between two coordinates (Haversine formula)
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth's radius in kilometers
	
	dLat := (lat2 - lat1) * 3.14159265359 / 180
	dLon := (lon2 - lon1) * 3.14159265359 / 180
	
	a := 0.5 - 0.5*math.Cos(dLat) + math.Cos(lat1*3.14159265359/180)*math.Cos(lat2*3.14159265359/180)*(1-math.Cos(dLon))*0.5
	
	return R * 2 * math.Asin(math.Sqrt(a))
}

// Round rounds a float64 to specified decimal places
func Round(val float64, places int) float64 {
	mult := math.Pow(10, float64(places))
	return math.Round(val*mult) / mult
}

// Min returns the minimum of two integers
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two integers
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Clamp clamps a value between min and max
func Clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
