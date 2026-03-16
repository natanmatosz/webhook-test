package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("POST /location", func(w http.ResponseWriter, r *http.Request) {
		if err := logRequest(r); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	})

	if err := http.ListenAndServe(":9100", mux); err != nil {
		log.Fatal(err)
	}
}

func logRequest(r *http.Request) error {
	file, err := os.OpenFile("requests.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		return err
	}

	var formattedJson bytes.Buffer
	currentTimestamp := time.Now()
	requestBody, err := io.ReadAll(r.Body)

	if err != nil {
		return err
	}

	if err := json.Indent(&formattedJson, requestBody, "", "   "); err != nil {
		return err
	}

	requestBody = formattedJson.Bytes()

	file.WriteString("Timestamp: " + currentTimestamp.Format(time.RFC3339) + "\n")
	file.WriteString("Method: " + r.Method + "\n")
	file.WriteString("URL: " + r.URL.String() + "\n")
	file.WriteString("Headers: " + r.Header.Get("Content-Type") + "\n")
	file.WriteString("Body: " + string(requestBody) + "\n")
	file.WriteString("--------------------------------------------------\n")

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	return nil
}
