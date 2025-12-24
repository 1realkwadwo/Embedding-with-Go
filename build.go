package main

import (
	"fmt"
	"log"
	"net/http"
)

type RequestContext struct {
	RequestID string
	Logger    *log.Logger
	UserAgent string
	
}

func (rc *RequestContext) LogRequest(message string) {
	rc.Logger.Printf("[%s] %s - %s", rc.RequestID, rc.UserAgent, message)
}

type APIHandler struct {
	RequestContext 
	Path           string
	AllowedMethods []string
}

func (ah APIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ah.LogRequest(fmt.Sprintf("Handling %s request for path: %s", r.Method, ah.Path))
	if r.URL.Path != ah.Path {
		http.NotFound(w, r)
		return
	}
	
	methodAllowed := false
	for _, m := range ah.AllowedMethods {
		if r.Method == m {
			methodAllowed = true
			break
		}
	}
	if !methodAllowed {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintf(w, "Hello from %s handler (Request ID: %s)", ah.Path, ah.RequestID)
}
func main() {

	appLogger := log.Default()
	
	homeHandler := APIHandler{
		RequestContext: RequestContext{
			RequestID: "req-abc-123",
			Logger:    appLogger,
			UserAgent: "Mozilla/5.0", 
		},
		Path:           "/home",
		AllowedMethods: []string{"GET"},
	}
	statusHandler := APIHandler{
		RequestContext: RequestContext{ 
			RequestID: "req-xyz-456",
			Logger:    appLogger,
			UserAgent: "PostmanRuntime/7.29.0",  
		},
		Path:           "/status",
		AllowedMethods: []string{"GET", "POST"},
	}

	http.Handle("/home", homeHandler)
	http.Handle("/status", statusHandler)
	fmt.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		appLogger.Fatalf("Server failed: %v", err)
	}
}