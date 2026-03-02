package main

import (
	
	"fmt"
	
	"math/rand"
	
	"time"

	"github.com/spf13/cobra"
)

var (
	amount      float64
	cardNumber  string
	merchant    string
	location    string
	mode        string
)

type Transaction struct {
	ID          string    `json:"id"`
	Amount      float64   `json:"amount"`
	CardNumber  string    `json:"card_number"`
	Merchant    string    `json:"merchant"`
	Location    string    `json:"location"`
	Timestamp   time.Time `json:"timestamp"`
}

type FraudResult struct {
	Transaction Transaction `json:"transaction"`
	RiskScore  float64    `json:"risk_score"`
	RiskLevel  string     `json:"risk_level"`
	Reasons    []string   `json:"reasons"`
	Decision   string     `json:"decision"`
}

var fraudRules = []Rule{
	{"HIGH_AMOUNT", 1000.0, 30},
	{"UNUSUAL_LOCATION", 0, 25},
	{"RAPID_TRANSACTIONS", 0, 20},
	{"FOREIGN_TRANSACTION", 0, 15},
	{"HIGH_RISK_MERCHANT", 0, 20},
}

type Rule struct {
	Name      string
	Threshold float64
	Score     float64
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "frauddetector",
		Short: "Real-time fraud detection",
		Run:   runDetect,
	}
	rootCmd.Flags().Float64VarP(&amount, "amount", "a", 0, "Transaction amount")
	rootCmd.Flags().StringVarP(&cardNumber, "card", "c", "", "Card number")
	rootCmd.Flags().StringVarP(&merchant, "merchant", "m", "", "Merchant name")
	rootCmd.Flags().StringVarP(&location, "location", "l", "", "Transaction location")
	rootCmd.Flags().StringVarP(&mode, "mode", "d", "check", "Mode: check, serve")
	rootCmd.Execute()
}

func runDetect(cmd *cobra.Command, args []string) {
	fmt.Printf("🔒 FraudDetector v1.0.0\n")
	
	if mode == "serve" {
		startServer()
		return
	}
	
	// Check single transaction
	if cardNumber == "" {
		cardNumber = generateCardNumber()
	}
	
	tx := Transaction{
		ID:         fmt.Sprintf("TX%d", time.Now().Unix()),
		Amount:     amount,
		CardNumber: maskCard(cardNumber),
		Merchant:   merchant,
		Location:   location,
		Timestamp:  time.Now(),
	}
	
	result := detectFraud(tx)
	
	fmt.Printf("\n📋 Transaction Analysis:\n")
	fmt.Printf("   ID: %s\n", result.Transaction.ID)
	fmt.Printf("   Amount: $%.2f\n", result.Transaction.Amount)
	fmt.Printf("   Card: %s\n", result.Transaction.CardNumber)
	fmt.Printf("   Merchant: %s\n", result.Transaction.Merchant)
	fmt.Printf("   Location: %s\n", result.Transaction.Location)
	
	fmt.Printf("\n📊 Risk Assessment:\n")
	fmt.Printf("   Risk Score: %.1f/100\n", result.RiskScore)
	fmt.Printf("   Risk Level: %s\n", result.RiskLevel)
	
	if len(result.Reasons) > 0 {
		fmt.Printf("\n⚠️  Risk Factors:\n")
		for _, r := range result.Reasons {
			fmt.Printf("   - %s\n", r)
		}
	}
	
	fmt.Printf("\n✅ Decision: %s\n", result.Decision)
}

func detectFraud(tx Transaction) FraudResult {
	var score float64
	var reasons []string
	
	// Check amount
	if tx.Amount > 1000 {
		score += 30
		reasons = append(reasons, "High amount transaction")
	}
	
	if tx.Amount > 5000 {
		score += 40
		reasons = append(reasons, "Very high amount - requires review")
	}
	
	// Check unusual location (simplified)
	highRiskLocations := []string{"RU", "CN", "IR", "KP", "SY"}
	for _, loc := range highRiskLocations {
		if tx.Location == loc {
			score += 25
			reasons = append(reasons, fmt.Sprintf("High risk location: %s", loc))
		}
	}
	
	// Check high risk merchants
	highRiskMerchants := []string{"gambling", "crypto", "offshore"}
	for _, m := range highRiskMerchants {
		if contains(tx.Merchant, m) {
			score += 20
			reasons = append(reasons, fmt.Sprintf("High risk merchant category: %s", m))
		}
	}
	
	// Check for suspicious card patterns
	if contains(tx.CardNumber, "4000") {
		score += 10
		reasons = append(reasons, "Suspicious card pattern")
	}
	
	// Determine risk level
	riskLevel := "LOW"
	if score >= 50 {
		riskLevel = "MEDIUM"
	}
	if score >= 75 {
		riskLevel = "HIGH"
	}
	
	// Decision
	decision := "APPROVE"
	if score >= 50 {
		decision = "REVIEW"
	}
	if score >= 75 {
		decision = "DECLINE"
	}
	
	// Cap score at 100
	if score > 100 {
		score = 100
	}
	
	return FraudResult{
		Transaction: tx,
		RiskScore:   score,
		RiskLevel:   riskLevel,
		Reasons:     reasons,
		Decision:    decision,
	}
}

func generateCardNumber() string {
	return fmt.Sprintf("4%d%d%d%d%d%d%d%d%d%d%d%d%d%d%d",
		rand.Intn(10), rand.Intn(10), rand.Intn(10), rand.Intn(10),
		rand.Intn(10), rand.Intn(10), rand.Intn(10), rand.Intn(10),
		rand.Intn(10), rand.Intn(10), rand.Intn(10), rand.Intn(10),
		rand.Intn(10), rand.Intn(10), rand.Intn(10))
}

func maskCard(card string) string {
	if len(card) < 4 {
		return "****"
	}
	return "****-****-****-" + card[len(card)-4:]
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		  (s == substr || 
		   containsAny(s, substr))
}

func containsAny(s, substr string) bool {
	lowerS := toLower(s)
	lowerSub := toLower(substr)
	for i := 0; i <= len(lowerS)-len(lowerSub); i++ {
		if lowerS[i:i+len(lowerSub)] == lowerSub {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

func startServer() {
	fmt.Println("🚀 Starting FraudDetector API server on :8080")
	fmt.Println("   POST /detect - Analyze transaction")
	fmt.Println("   GET  /health - Health check")
	
	// Simple demo - just print that it would start
	fmt.Println("\n⚠️  Server mode requires more setup")
	fmt.Println("   Run with Redis and ML model for production")
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
