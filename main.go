package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"gopkg.in/yaml.v3"
)

type Route struct {
	Path        string `yaml:"path"`
	Code        int    `yaml:"code"`
	Response    string `yaml:"response"`
	ContentType string `yaml:"content_type"`
}

type Config struct {
	Routes []Route `yaml:"routes"`
}

func main() {
	configFile := flag.String("config", "config.yaml", "Path to config file")
	port := flag.String("port", "8080", "Port to listen on")
	flag.Parse()

	// Read config file
	data, err := os.ReadFile(*configFile)
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		log.Fatalf("Error parsing config file: %v", err)
	}

	// Register routes
	mux := http.NewServeMux()
	for _, route := range config.Routes {
		route := route // capture loop variable

		// Default status code to 200
		if route.Code == 0 {
			route.Code = 200
		}

		// Default content type to json
		contentType := route.ContentType
		if contentType == "" {
			contentType = "json"
		}

		// Map content type shortcuts
		contentTypeMap := map[string]string{
			"json": "application/json",
			"xml":  "application/xml",
			"text": "text/plain",
			"html": "text/html",
		}

		fullContentType, ok := contentTypeMap[contentType]
		if !ok {
			fullContentType = contentType // Use as-is if not a shortcut
		}

		mux.HandleFunc(route.Path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", fullContentType)
			w.WriteHeader(route.Code)

			// If content type is JSON and response is not already JSON, wrap it
			if fullContentType == "application/json" && !isJSON(route.Response) {
				jsonResponse := map[string]string{"message": route.Response}
				json.NewEncoder(w).Encode(jsonResponse)
			} else {
				fmt.Fprint(w, route.Response)
			}

			log.Printf("%s %s -> %d", r.Method, r.URL.Path, route.Code)
		})

		log.Printf("Registered: %s -> %d (%s)", route.Path, route.Code, fullContentType)
	}

	addr := ":" + *port
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func isJSON(s string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(s), &js) == nil
}
