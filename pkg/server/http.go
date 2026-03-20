package server

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/dodit-widihantoro/go-chatbot/pkg/common"
	"github.com/dodit-widihantoro/go-chatbot/pkg/oauth20"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type HttpService struct {
	common *common.SystemService
}

func NewHttpService(common_ *common.SystemService) (*HttpService, error) {

	return &HttpService{
		common: common_,
	}, nil
}

func (hs *HttpService) Start() error {

	e := echo.New()
	e.Static("/js", "public/js")
	e.Static("/css", "public/css")
	e.Use(middleware.RequestLogger())

	e.GET("/", func(c *echo.Context) error {
		//return c.String(http.StatusOK, "Hello, World!")
		return c.File("public/index.html")
	})

	if err := e.Start(":" + os.Getenv("WEB_SERVER_PORT")); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	} else {
		e.Logger.Info("Server Started using port "+os.Getenv("WEB_SERVER_PORT"), "info", err)
	}

	return nil
}

func (hs *HttpService) StartSSO() error {

	server := oauth20.NewOAuth2Server()

	// Register a test client
	server.RegisterClient(&oauth20.Client{
		ID:           "client123",
		Secret:       "secret456",
		RedirectURIs: []string{"http://localhost:7070/callback"},
		Name:         "Test Client",
	})

	// Set up routes
	http.HandleFunc("/authorize", server.HandleAuthorize)
	http.HandleFunc("/token", server.HandleToken)
	http.HandleFunc("/resource", server.HandleResource)

	log.Println("OAuth 2.0 server starting on :" + os.Getenv("SSO_SERVER_PORT"))
	log.Fatal(http.ListenAndServe(":"+os.Getenv("SSO_SERVER_PORT"), nil))

	return nil
}

func (hs *HttpService) StartCLIENT() error {

	client := oauth20.NewOAuth2Client(
		"client123",
		"secret456",
		"http://localhost:"+os.Getenv("SSO_SERVER_PORT")+"/authorize",
		"http://localhost:"+os.Getenv("SSO_SERVER_PORT")+"/token",
		"http://localhost:"+os.Getenv("CLIENT_SERVER_PORT")+"/callback",
		"read write",
	)

	// Start a simple server to handle the OAuth callback
	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		state := r.URL.Query().Get("state")

		if state != client.State {
			http.Error(w, "State mismatch", http.StatusBadRequest)
			return
		}

		// Exchange code for tokens
		token, err := client.ExchangeCode(code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "Access Token: %s\n", token.AccessToken)
		fmt.Fprintf(w, "Refresh Token: %s\n", token.RefreshToken)
		fmt.Fprintf(w, "Expires In: %d seconds\n", token.ExpiresIn)

		// Call protected API
		result, err := client.CallProtectedAPI("http://localhost:"+os.Getenv("SSO_SERVER_PORT")+"/resource", token.AccessToken)
		if err != nil {
			fmt.Fprintf(w, "Error calling API: %v\n", err)
			return
		}

		fmt.Fprintf(w, "\nProtected API Response:\n")
		for k, v := range result {
			fmt.Fprintf(w, "%s: %v\n", k, v)
		}
	})

	// Home page with login link
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		authURL := client.GetAuthURL("randomstate123")
		fmt.Fprintf(w, `<a href="%s">Login with OAuth</a>`, authURL)
	})

	log.Println("OAuth 2.0 client starting on :" + os.Getenv("CLIENT_SERVER_PORT"))
	log.Fatal(http.ListenAndServe(":"+os.Getenv("CLIENT_SERVER_PORT"), nil))

	return nil
}

func (hs *HttpService) StartHttp() error {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!") // Write the response body
	})

	// Optional: Add another route
	http.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hi there!")
	})

	// Start the server and listen on port 8080
	port := ":" + os.Getenv("WEB_SERVER_PORT")
	fmt.Printf("Server is running on port %s\n", port)
	// log.Fatal will log any errors and terminate the program if the server fails to start
	log.Fatal(http.ListenAndServe(port, nil))

	log.Printf("Server Stated")

	return nil
}
