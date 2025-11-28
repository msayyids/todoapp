package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func RequestBody(request *http.Request, result any) error {
	defer request.Body.Close()

	decoder := json.NewDecoder(request.Body)
	err := decoder.Decode(result)

	if err != nil && err != io.EOF {
		return fmt.Errorf("failed to decode JSON body: %w", err)
	}
	return nil
}

func ResponseBody(w http.ResponseWriter, response any, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	encoder := json.NewEncoder(w)
	err := encoder.Encode(response)
 
	if err != nil {
		fmt.Printf("WARNING: Failed to encode response body: %v\n", err)
	}
}
