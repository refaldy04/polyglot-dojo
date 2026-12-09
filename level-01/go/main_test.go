package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPaymentHandler(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedValid  bool
		expectedError  string
	}{
		// TODO 1: Define test cases
		{
			name:           "Valid payment",
			body:           `{"amount": 15000, "balance": 50000}`,
			expectedStatus: http.StatusOK,
			expectedValid:  true,
			expectedError:  "",
		},
		{
			name:           "Invalid amount",
			body:           `{"amount": 0, "balance": 50000}`,
			expectedStatus: http.StatusBadRequest,
			expectedValid:  false,
			expectedError:  "INVALID_AMOUNT",
		},
		{
			name:           "Below minimum",
			body:           `{"amount": 9999, "balance": 50000}`,
			expectedStatus: http.StatusBadRequest,
			expectedValid:  false,
			expectedError:  "BELOW_MINIMUM",
		},
		{
			name:           "Minimum boundary",
			body:           `{"amount": 10000, "balance": 50000}`,
			expectedStatus: http.StatusOK,
			expectedValid:  true,
			expectedError:  "",
		},
		{
			name:           "Insufficient balance",
			body:           `{"amount": 60000, "balance": 50000}`,
			expectedStatus: http.StatusBadRequest,
			expectedValid:  false,
			expectedError:  "INSUFFICIENT_BALANCE",
		},
		{
			name:           "Invalid JSON",
			body:           `{"amount": 60000, "balance": 50000`,
			expectedStatus: http.StatusBadRequest,
			expectedValid:  false,
			expectedError:  "INVALID_JSON",
		},
		{
			name:           "Malformed JSON",
			body:           "abc",
			expectedStatus: http.StatusBadRequest,
			expectedValid:  false,
			expectedError:  "INVALID_JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO 2: Create POST request with JSON body
			req, _ := http.NewRequest("POST", "/payments/validate", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")

			// TODO 3: Create response recorder
			rr := httptest.NewRecorder()

			// TODO 4: Execute paymentHandler()
			paymentHandler(rr, req)
			responseBody := rr.Body.String()

			// TODO 5: Assert HTTP status code
			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d. Response body: %s", tt.expectedStatus, rr.Code, responseBody)
			}

			// TODO 6: Decode response JSON
			var response map[string]any
			err := json.NewDecoder(rr.Body).Decode(&response)
			if err != nil {
				t.Errorf("Failed to decode response JSON: %v", err)
			}

			// TODO 7: Assert value AND type of "valid"
			valid, ok := response["valid"]
			if !ok {
				t.Error("Expected 'valid' field in response")
			}
			if valid != tt.expectedValid {
				t.Errorf("Expected 'valid' to be %v, got %v. response: %s", tt.expectedValid, valid, responseBody)
			}

			// TODO 8: Assert value AND type of "error" if expectedError is not empty
			if tt.expectedError != "" {
				if response["error"] != tt.expectedError {
					t.Errorf(
						"Expected error %s, got %v",
						tt.expectedError,
						response["error"],
					)
				}
			} else {
				if _, exists := response["error"]; exists {
					t.Error("Unexpected error field")
				}
			}
		})
	}
}
