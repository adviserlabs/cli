package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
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
)

type PaymentMethod struct {
	ID       string `json:"id"`
	Last4    string `json:"last4"`
	Brand    string `json:"brand"`
	ExpMonth string `json:"exp_month"`
	ExpYear  string `json:"exp_year"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

type PaymentMethodRequest struct {
	CardNumber string `json:"cardNumber"`
	ExpMonth   string `json:"expMonth"`
	ExpYear    string `json:"expYear"`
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
				log.Error(err.Error())
				return
			}

			// If payment methods exist, display them and ask if user wants to add a new one
			if len(paymentMethods) > 0 {
				fmt.Println("You already have payment methods set up.")
				fmt.Println("Here are your existing payment methods:")

				table := tablewriter.NewWriter(os.Stdout)
				table.SetHeader([]string{"NAME", "EMAIL", "LAST FOUR NUMBER OF CARD", "EXP MONTH", "EXP YEAR"})
				for _, pm := range paymentMethods {
					table.Append([]string{pm.Name, pm.Email, pm.Last4, pm.ExpMonth, pm.ExpYear})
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
				log.Error("Failed to collect payment information")
				return
			}

			// Send payment information to backend
			reqBody, err := json.Marshal(paymentInfo)
			if err != nil {
				log.Error(fmt.Sprintf("Error marshaling payment info: %v", err))
				return
			}

			resp, err := fetchAPIWithAuth("POST", "/api/v1/payment/org/", reqBody)
			if err != nil {
				log.Error(err.Error())
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				log.Error(fmt.Sprintf("Failed to create payment method: Status code %d", resp.StatusCode))
				return
			}

			var response PaymentMethodResponse
			if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
				log.Error(fmt.Sprintf("Error decoding response: %v", err))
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
				log.Error(err.Error())
				return
			}

			// Display payment methods
			if len(paymentMethods) == 0 {
				fmt.Println("You don't have any payment methods set up.")
				fmt.Println("Use 'billing create' to add a payment method.")
				return
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"NAME", "EMAIL", "LAST FOUR NUMBER OF CARD", "EXP MONTH", "EXP YEAR"})
			for _, pm := range paymentMethods {
				table.Append([]string{pm.Name, pm.Email, pm.Last4, pm.ExpMonth, pm.ExpYear})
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
	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "https://api.adviser.sh"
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

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error making request: %v", err)
	}

	return resp, nil
}

func getPaymentMethods() ([]PaymentMethod, error) {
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
		return nil, fmt.Errorf("Failed to get payment methods: Status code %d", resp.StatusCode)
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

