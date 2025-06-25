package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/adviserlabs/cli/golang/utils/credentials"
	"github.com/adviserlabs/cli/golang/utils/logger"
	"github.com/adviserlabs/cli/golang/utils/requestid"
)

type PaymentMethod struct {
	ID       string      `json:"id"`
	Last4    string      `json:"last4"`
	Brand    string      `json:"brand"`
	ExpMonth json.Number `json:"exp_month"`
	ExpYear  json.Number `json:"exp_year"`
	Name     string      `json:"name"`
	Email    string      `json:"email"`
}

type PaymentMethodRequest struct {
	CardNumber string `json:"card_number"`
	ExpMonth   string `json:"exp_month"`
	ExpYear    string `json:"exp_year"`
	CVC        string `json:"cvc"`
	Name       string `json:"name"`
	Email      string `json:"email"`
}

type PaymentMethodResponse struct {
	PaymentMethod PaymentMethod `json:"paymentMethod"`
}

type PaymentMethodsResponse struct {
	PaymentMethods []PaymentMethod `json:"payment_methods"`
}

type ErrorResponse struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

type ValidationErrorResponse struct {
	Error map[string][]string `json:"error"`
}

func NewBillingCmd() *cobra.Command {
	log := logger.GetLogger()

	billingCmd := &cobra.Command{
		Use:   "billing",
		Short: "Commands related to billing",
		Long:  "Commands for managing payment methods and billing information",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	// Create subcommand
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a payment method",
		Long:  "Add a new payment method to your account",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running billing create command")

			// Check existing payment methods
			paymentMethods, err := getPaymentMethods()
			if err != nil {
				log.Error(requestid.FormatError(err.Error()))
				return
			}

			// If payment methods exist, display them and ask if user wants to add a new one
			if len(paymentMethods) > 0 {
				fmt.Println("You already have payment methods set up.")
				fmt.Println("Here are your existing payment methods:")

				table := tablewriter.NewWriter(os.Stdout)
				table.SetHeader([]string{"NAME", "EMAIL", "CARD SUFFIX", "EXP MONTH", "EXP YEAR"})
				table.SetBorder(false)
				table.SetCenterSeparator("---")
				table.SetColumnSeparator(" | ")
				table.SetHeaderLine(true)
				table.SetRowLine(false)
				for _, pm := range paymentMethods {
					table.Append([]string{pm.Name, pm.Email, pm.Last4, string(pm.ExpMonth), string(pm.ExpYear)})
				}
				table.Render()

				reader := bufio.NewReader(os.Stdin)
				fmt.Print("Do you want to add a new payment method? (y/n) ")
				response, _ := reader.ReadString('\n')
				response = strings.TrimSpace(strings.ToLower(response))

				if response != "y" {
					return
				}
			}

			// Collect payment information
			paymentInfo := collectPaymentInfo()
			if paymentInfo == nil {
				log.Error(requestid.FormatError("Failed to collect payment information"))
				return
			}

			// Send payment information to backend
			reqBody, err := json.Marshal(paymentInfo)
			if err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error marshaling payment info: %v", err)))
				return
			}

			resp, err := fetchAPIWithAuth("POST", "/api/v1/payment/org/", reqBody)
			if err != nil {
				log.Error(requestid.FormatError(err.Error()))
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				// Read response body for detailed error information
				body, readErr := io.ReadAll(resp.Body)
				if readErr != nil {
					log.Debug(fmt.Sprintf("Failed to read error response body: %v", readErr))
					log.Error(requestid.FormatError("Failed to create payment method: Unable to read server response"))
				} else {
					log.Debug(fmt.Sprintf("Payment method creation failed - Status: %d, Response: %s", resp.StatusCode, string(body)))
					// Translate the error to a human-readable message
					humanError := translatePaymentError(resp.StatusCode, string(body))
					log.Error(requestid.FormatError(humanError))
				}
				return
			}

			var response PaymentMethodResponse
			if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
				log.Error(requestid.FormatError(fmt.Sprintf("Error decoding response: %v", err)))
				return
			}

			log.Info("Payment method created successfully")
			log.Debug(fmt.Sprintf("Created payment method: %+v", response.PaymentMethod))
		},
	}

	// List subcommand
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List payment methods",
		Long:  "Display all payment methods associated with your account",
		Run: func(cmd *cobra.Command, args []string) {
			log.Debug("Running billing list command")

			// Check existing payment methods
			paymentMethods, err := getPaymentMethods()
			if err != nil {
				log.Error(requestid.FormatError(err.Error()))
				return
			}

			// Display payment methods
			if len(paymentMethods) == 0 {
				fmt.Println("You don't have any payment methods set up.")
				fmt.Println("Use 'billing create' to add a payment method.")
				return
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"NAME", "EMAIL", "CARD SUFFIX", "EXP MONTH", "EXP YEAR"})
			table.SetBorder(false)
			table.SetCenterSeparator("---")
			table.SetColumnSeparator(" | ")
			table.SetHeaderLine(true)
			table.SetRowLine(false)
			for _, pm := range paymentMethods {
				table.Append([]string{pm.Name, pm.Email, pm.Last4, string(pm.ExpMonth), string(pm.ExpYear)})
			}
			table.Render()
		},
	}

	// Add all subcommands to the billing command
	billingCmd.AddCommand(createCmd)
	billingCmd.AddCommand(listCmd)

	return billingCmd
}

func collectPaymentInfo() *PaymentMethodRequest {
	reader := bufio.NewReader(os.Stdin)
	info := &PaymentMethodRequest{}

	// Collect card number
	for {
		fmt.Print("Enter your credit card number: ")
		cardNumber, _ := reader.ReadString('\n')
		cardNumber = strings.TrimSpace(cardNumber)

		if isValidCardNumber(cardNumber) {
			info.CardNumber = cardNumber
			// Mask the card number display: show first 4 and last 4 digits
			if len(cardNumber) >= 8 {
				masked := cardNumber[:4] + strings.Repeat("*", len(cardNumber)-8) + cardNumber[len(cardNumber)-4:]
				// Move cursor up one line and overwrite the previous input
				fmt.Printf("\033[1A\033[KEnter your credit card number: %s\n", masked)
			}
			break
		}
		fmt.Println("Invalid card number. It must be 13-19 digits long.")
	}

	// Collect expiration date
	for {
		fmt.Print("Enter expiration month (MM): ")
		expMonth, _ := reader.ReadString('\n')
		expMonth = strings.TrimSpace(expMonth)

		fmt.Print("Enter expiration year (YYYY): ")
		expYear, _ := reader.ReadString('\n')
		expYear = strings.TrimSpace(expYear)

		if isValidExpiry(expMonth, expYear) {
			info.ExpMonth = expMonth
			info.ExpYear = expYear
			break
		}
		fmt.Println("Invalid expiration date. Ensure the month is 1-12 and the year is not in the past.")
	}

	// Collect CVC
	for {
		fmt.Print("Enter CVC: ")
		cvc, _ := reader.ReadString('\n')
		cvc = strings.TrimSpace(cvc)

		if isValidCVC(cvc) {
			info.CVC = cvc
			// Mask the CVC display with asterisks
			// Move cursor up one line and overwrite the previous input
			fmt.Printf("\033[1A\033[KEnter CVC: %s\n", strings.Repeat("*", len(cvc)))
			break
		}
		fmt.Println("Invalid CVC. It must be 3 or 4 digits.")
	}

	// Collect name
	fmt.Print("Enter name on card: ")
	name, _ := reader.ReadString('\n')
	info.Name = strings.TrimSpace(name)

	// Collect email
	for {
		fmt.Print("Enter email: ")
		email, _ := reader.ReadString('\n')
		email = strings.TrimSpace(email)

		if isValidEmail(email) {
			info.Email = email
			break
		}
		fmt.Println("Invalid email format. Please enter a valid email address.")
	}

	fmt.Println("Payment details collected successfully!")
	return info
}

func isValidCardNumber(cardNumber string) bool {
	match, _ := regexp.MatchString(`^\d{13,19}$`, cardNumber)
	return match
}

func isValidExpiry(month, year string) bool {
	monthNum, err := strconv.Atoi(month)
	if err != nil || monthNum < 1 || monthNum > 12 {
		return false
	}

	yearNum, err := strconv.Atoi(year)
	if err != nil {
		return false
	}

	currentYear := time.Now().Year()
	return yearNum >= currentYear
}

func isValidCVC(cvc string) bool {
	match, _ := regexp.MatchString(`^\d{3,4}$`, cvc)
	return match
}

func isValidEmail(email string) bool {
	match, _ := regexp.MatchString(`^[^@\s]+@[^@\s]+\.[^@\s]+$`, email)
	return match
}

func fetchAPIWithAuth(method, endpoint string, body []byte) (*http.Response, error) {
	// Validate credentials
	valid, errMsg := credentials.ValidateCredentials()
	if !valid {
		return nil, fmt.Errorf("Please log in to run this command: %s", errMsg)
	}

	// Get backend URL from environment or use default
	backendURL := os.Getenv("ACP_URL")
	if backendURL == "" {
		backendURL = "https://acp.prod.adviser.sh"
	}

	// Load credentials
	creds, err := credentials.LoadCredentials()
	if err != nil {
		return nil, fmt.Errorf("Error loading credentials: %v", err)
	}

	// Create request
	url := fmt.Sprintf("%s%s", backendURL, endpoint)
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("Error creating request: %v", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", creds["accessToken"]))
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	requestid.AddToRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error making request: %v", err)
	}

	return resp, nil
}

func getPaymentMethods() ([]PaymentMethod, error) {
	log := logger.GetLogger()
	resp, err := fetchAPIWithAuth("GET", "/api/v1/payment/org/", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// Continue processing
	case http.StatusForbidden:
		return nil, fmt.Errorf("You are not logged in as an organization admin")
	case http.StatusNotFound:
		return nil, fmt.Errorf("You appear to have no organization with billing methods")
	case http.StatusInternalServerError:
		return nil, fmt.Errorf("Unknown error occurred. Please contact support@adviser.sh")
	default:
		// Read response body for detailed error information
		body, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			log.Debug(fmt.Sprintf("Failed to read error response body: %v", readErr))
			return nil, fmt.Errorf("Failed to get payment methods: Status code %d", resp.StatusCode)
		} else {
			log.Debug(fmt.Sprintf("Get payment methods failed - Status: %d, Response: %s", resp.StatusCode, string(body)))
			// Translate the error to a human-readable message
			humanError := translatePaymentError(resp.StatusCode, string(body))
			return nil, fmt.Errorf(humanError)
		}
	}

	var response PaymentMethodsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		// If we fail to decode as a response with an array, try decoding as an empty object
		// This handles the case when there are no payment methods
		if err.Error() == "json: cannot unmarshal object into Go value of type cmd.PaymentMethodsResponse" {
			return []PaymentMethod{}, nil
		}
		return nil, fmt.Errorf("Error decoding payment methods: %v", err)
	}

	return response.PaymentMethods, nil
}

// translatePaymentError translates Stripe error codes/messages into human-readable messages
func translatePaymentError(statusCode int, responseBody string) string {
	// First try to parse Django-style validation errors
	var validationResp ValidationErrorResponse
	if err := json.Unmarshal([]byte(responseBody), &validationResp); err == nil && len(validationResp.Error) > 0 {
		var errors []string
		for field, messages := range validationResp.Error {
			fieldName := translateFieldName(field)
			for _, message := range messages {
				errors = append(errors, fmt.Sprintf("%s: %s", fieldName, message))
			}
		}
		if len(errors) > 0 {
			return fmt.Sprintf("Payment validation failed: %s", strings.Join(errors, "; "))
		}
	}

	// Try to parse Stripe-style error response
	var errorResp ErrorResponse
	if err := json.Unmarshal([]byte(responseBody), &errorResp); err == nil && errorResp.Error.Message != "" {
		// Common Stripe error translations
		switch errorResp.Error.Code {
		case "card_declined":
			return "Your card was declined. Please try a different payment method or contact your bank."
		case "expired_card":
			return "Your card has expired. Please use a different payment method."
		case "incorrect_cvc":
			return "The security code (CVC) you entered is incorrect. Please check and try again."
		case "incorrect_number":
			return "The card number you entered is incorrect. Please check and try again."
		case "processing_error":
			return "There was an error processing your payment. Please try again or use a different card."
		case "card_not_supported":
			return "This type of card is not supported. Please try a different payment method."
		case "invalid_expiry_month", "invalid_expiry_year":
			return "The expiration date you entered is invalid. Please check and try again."
		case "postal_code_invalid":
			return "The postal code you entered is invalid. Please check your billing address."
		default:
			// Use the original error message from Stripe if we don't have a specific translation
			if errorResp.Error.Message != "" {
				return fmt.Sprintf("Payment failed: %s", errorResp.Error.Message)
			}
		}
	}

	// Fallback to generic messages based on status code
	switch statusCode {
	case 400:
		return "Invalid payment information provided. Please check your card details and try again."
	case 402:
		return "Your payment was declined. Please try a different payment method or contact your bank."
	case 403:
		return "You don't have permission to perform this payment operation."
	case 404:
		return "Payment method not found or billing information is not set up correctly."
	case 429:
		return "Too many payment attempts. Please wait a moment and try again."
	default:
		return fmt.Sprintf("Payment failed with status code %d. Please try again or contact support.", statusCode)
	}
}

// translateFieldName converts API field names to user-friendly names
func translateFieldName(field string) string {
	switch field {
	case "card_number":
		return "Card number"
	case "exp_month":
		return "Expiration month"
	case "exp_year":
		return "Expiration year"
	case "cvc":
		return "Security code (CVC)"
	case "name":
		return "Name on card"
	case "email":
		return "Email"
	default:
		return field
	}
}
