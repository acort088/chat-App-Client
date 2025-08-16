package main

import (
	"fmt"
	"net/http"
	"os"
	"io"
)


func main() {

	res, err := http.Get("http://localhost:8080")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error at http get: %v", err)
	}
	
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "error at status code: %v", err)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error at readall: %v", err)
	}
	
	fmt.Println(string(body))

}
