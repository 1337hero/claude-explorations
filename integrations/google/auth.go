// OAuth2 flow and token management for Google API integration.
//
// This is a reference implementation extracted from a larger agent system.
// It demonstrates proper OAuth2 with:
//   - Local callback server for browser-based consent
//   - Manual fallback when port is unavailable
//   - Token persistence in SQLite (not plaintext files)
//   - Auto-refresh with persistence (tokens survive restarts)
//   - CSRF state parameter validation
//
// The TokenStore interface abstracts persistence — swap SQLite for
// whatever backend you prefer.

package google

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type TokenStore interface {
	Save(token *oauth2.Token) error
	Get() (*oauth2.Token, error)
}

type OAuthConfig struct {
	ClientID     string   `yaml:"client_id"`
	ClientSecret string   `yaml:"client_secret"`
	Scopes       []string `yaml:"scopes"`
}

func NewOAuth2Config(cfg OAuthConfig) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Endpoint:     google.Endpoint,
		RedirectURL:  "http://localhost:8085/callback",
		Scopes:       cfg.Scopes,
	}
}

func RunConsentFlow(cfg *oauth2.Config, store TokenStore) error {
	stateBytes := make([]byte, 16)
	if _, err := rand.Read(stateBytes); err != nil {
		return fmt.Errorf("generate state: %w", err)
	}
	state := hex.EncodeToString(stateBytes)

	authURL := cfg.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
		oauth2.SetAuthURLParam("prompt", "consent"),
	)

	ln, err := net.Listen("tcp", ":8085")
	if err != nil {
		return runManualFlow(cfg, authURL, store)
	}

	return runServerFlow(cfg, ln, authURL, state, store)
}

func runManualFlow(cfg *oauth2.Config, authURL string, store TokenStore) error {
	fmt.Println("Visit this URL to authorize:")
	fmt.Println(authURL)
	fmt.Println()
	fmt.Print("Paste the authorization code: ")

	var code string
	if _, err := fmt.Scanln(&code); err != nil {
		return fmt.Errorf("read code: %w", err)
	}

	token, err := cfg.Exchange(context.Background(), code)
	if err != nil {
		return fmt.Errorf("exchange code: %w", err)
	}

	return store.Save(token)
}

func runServerFlow(cfg *oauth2.Config, ln net.Listener, authURL, state string, store TokenStore) error {
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		if errMsg := r.URL.Query().Get("error"); errMsg != "" {
			http.Error(w, "authorization failed: "+errMsg, http.StatusBadRequest)
			errCh <- fmt.Errorf("authorization denied: %s", errMsg)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "<html><body><h1>Authorization successful!</h1><p>You can close this tab.</p></body></html>")
		codeCh <- code
	})

	server := &http.Server{Handler: mux}

	go func() {
		if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	fmt.Println("Opening browser for Google authorization...")
	fmt.Printf("If browser doesn't open, visit: %s\n", authURL)

	_ = exec.Command("xdg-open", authURL).Start()

	timeout := time.After(5 * time.Minute)
	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		_ = server.Close()
		return err
	case <-timeout:
		_ = server.Close()
		return fmt.Errorf("authorization timed out after 5 minutes")
	}

	token, err := cfg.Exchange(context.Background(), code)
	if err != nil {
		_ = server.Close()
		return fmt.Errorf("exchange code: %w", err)
	}

	if err := store.Save(token); err != nil {
		_ = server.Close()
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)

	fmt.Println("Authorization successful! Token saved.")
	return nil
}

// persistingTokenSource wraps an oauth2.TokenSource and persists
// refreshed tokens automatically. This ensures token refreshes
// survive process restarts without re-authentication.
type persistingTokenSource struct {
	src   oauth2.TokenSource
	store TokenStore
	mu    sync.Mutex
	last  *oauth2.Token
}

func (p *persistingTokenSource) Token() (*oauth2.Token, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	tok, err := p.src.Token()
	if err != nil {
		return nil, err
	}

	if p.last == nil || p.last.AccessToken != tok.AccessToken {
		toSave := &oauth2.Token{
			AccessToken:  tok.AccessToken,
			TokenType:    tok.TokenType,
			RefreshToken: tok.RefreshToken,
			Expiry:       tok.Expiry,
		}
		if toSave.RefreshToken == "" {
			existing, err := p.store.Get()
			if err == nil && existing != nil {
				toSave.RefreshToken = existing.RefreshToken
			}
		}
		if err := p.store.Save(toSave); err != nil {
			log.Printf("warn: failed to persist refreshed token: %v", err)
		}
		p.last = tok
	}

	return tok, nil
}

func TokenSource(cfg *oauth2.Config, store TokenStore) oauth2.TokenSource {
	existing, _ := store.Get()
	underlying := cfg.TokenSource(context.Background(), existing)
	reuse := oauth2.ReuseTokenSource(existing, underlying)
	return &persistingTokenSource{
		src:   reuse,
		store: store,
	}
}
