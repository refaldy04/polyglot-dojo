package main

// help bagaimana cara file ini bisa baca paymentHandler() dari main.go?
// Jawaban: Karena file ini berada di package yang sama dengan main.go, sehingga bisa mengakses fungsi paymentHandler() secara langsung tanpa perlu import.

// saya menjalankan ini error go test -v -count=1 ./level-01/go/main_test.go
// # command-line-arguments [command-line-arguments.test]
// jawaban: Error ini muncul karena file main_test.go tidak memiliki package yang sama dengan main.go. Untuk memperbaikinya, pastikan kedua file berada dalam package yang sama, misalnya package main. Jika sudah berada dalam package yang sama, maka fungsi paymentHandler() dapat diakses langsung dari main_test.go tanpa perlu import tambahan.

// package yang sama tu gimana? package yang sama maksudnya kedua file berada dalam folder yang sama dan memiliki deklarasi package yang sama di bagian atas file. Misalnya, jika main.go memiliki deklarasi `package main`, maka main_test.go juga harus memiliki deklarasi `package main`. Dengan begitu, kedua file akan berada dalam package yang sama dan dapat saling mengakses fungsi dan variabel yang dideklarasikan di dalamnya.

// kan udah itu dipaling atas?
// jawaban: Ya, deklarasi package sudah ada di bagian atas file main_test.go. Pastikan juga bahwa kedua file berada dalam folder yang sama. Jika masih mengalami error, coba jalankan perintah `go test` dari direktori yang sama dengan kedua file tersebut, atau pastikan tidak ada kesalahan penamaan file atau folder.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPaymentHandler(t *testing.T) {
	// TODO 1: Create POST request with JSON body
	jsonBody := `{"amount":`
	req, _ := http.NewRequest("POST", "/payments/validate", strings.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	// TODO 2: Create response recorder
	rr := httptest.NewRecorder()

	// TODO 3: Execute paymentHandler()
	paymentHandler(rr, req)
	responseBody := rr.Body.String()

	// TODO 4: Assert HTTP status code
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d. Response body: %s", http.StatusOK, rr.Code, responseBody)
	}

	// TODO 5: Decode response JSON
	var response map[string]any
	err := json.NewDecoder(rr.Body).Decode(&response)
	if err != nil {
		t.Errorf("Failed to decode response JSON: %v", err)
	}

	// TODO 6: Assert value AND type of "valid"
	valid, ok := response["valid"]
	if !ok {
		t.Error("Expected 'valid' field in response")
	}
	if valid != true {
		t.Errorf("Expected 'valid' to be true, got %v. response: %s", valid, responseBody)
	}
}
