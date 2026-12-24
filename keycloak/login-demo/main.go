package main

import (
	"fmt"
	"log"
	"net/http"

	"context"
	"crypto/rand"
	"time"

	"golang.org/x/oauth2"
)

var loginConfig = oauth2.Config{
	ClientID:    "banking-web",
	RedirectURL: "http://127.0.0.1:8084/login-finished",
	Scopes:      []string{"openid"},
	Endpoint: oauth2.Endpoint{
		AuthURL:   "http://127.0.0.1:8083/realms/banking/protocol/openid-connect/auth",
		TokenURL:  "http://127.0.0.1:8083/realms/banking/protocol/openid-connect/token",
		AuthStyle: oauth2.AuthStyleInParams,
	},
}

func setLoginCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/login-finished",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func login(w http.ResponseWriter, r *http.Request) {
	state := rand.Text()
	verifier := oauth2.GenerateVerifier()

	setLoginCookie(w, "login_state", state, 300)
	setLoginCookie(w, "pkce_verifier", verifier, 300)

	authURL := loginConfig.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, authURL, http.StatusFound)
}

func loginFinished(w http.ResponseWriter, r *http.Request) {
	stateCookie, err := r.Cookie("login_state")
	if err != nil {
		http.Error(w, "Почни вхід заново через /login", http.StatusBadRequest)
		return
	}

	receivedState := r.URL.Query().Get("state")
	if receivedState == "" || receivedState != stateCookie.Value {
		http.Error(w, "State не збігається. Почни вхід заново.", http.StatusBadRequest)
		return
	}

	verifierCookie, err := r.Cookie("pkce_verifier")
	if err != nil || verifierCookie.Value == "" {
		http.Error(w, "Почни вхід заново через /login", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Код входу не передали", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	token, err := loginConfig.Exchange(ctx, code, oauth2.VerifierOption(verifierCookie.Value))
	if err != nil || token.AccessToken == "" {
		http.Error(w, "Keycloak не видав токен. Почни вхід заново через /login.", http.StatusBadGateway)
		return
	}

	fmt.Fprintln(w, "Застосунок отримав токен", token.AccessToken)
}

func main() {
	http.HandleFunc("GET /login-finished", loginFinished)
	http.HandleFunc("GET /login", login)

	log.Println("Застосунок слухає http://127.0.0.1:8084")
	err := http.ListenAndServe("127.0.0.1:8084", nil)
	if err != nil {
		log.Fatal(err)
	}
}
