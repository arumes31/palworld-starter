package web

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

var sessionKey []byte

// The session key is derived from SESSION_KEY so cookies survive restarts;
// without it a random key is used and every restart logs visitors out
// mid-captcha.
func init() {
	if v := os.Getenv("SESSION_KEY"); v != "" {
		if len(v) < 32 {
			log.Println("WARNING: SESSION_KEY is shorter than 32 characters; use a long random value (e.g. openssl rand -hex 32)")
		}
		sum := sha256.Sum256([]byte(v))
		sessionKey = sum[:]
		return
	}
	log.Println("SESSION_KEY not set - sessions will not survive restarts")
	sessionKey = make([]byte, 32)
	if _, err := rand.Read(sessionKey); err != nil {
		log.Fatalf("Failed to generate random session key: %v", err)
	}
}

// SessionData is the encrypted per-visitor session stored in a cookie.
type SessionData struct {
	// CaptchaID references the pending challenge in the server-side
	// captchaStore; the answer itself never leaves the server.
	CaptchaID   string `json:"captcha_id,omitempty"`
	LastCaptcha string `json:"last_captcha"`
	Language    string `json:"language"`
	CsrfToken   string `json:"csrf_token"`

	// Admin session. AdminScope is admin.ScopeAll ("*") for a global admin or
	// a single server id for a per-server admin; empty when not logged in.
	AdminScope    string `json:"admin_scope,omitempty"`
	AdminRevision string `json:"admin_revision,omitempty"`
	AdminExpires  int64  `json:"admin_expires,omitempty"` // unix; admin session validity
	// AdminSessionID is a per-login nonce; logout revokes it server-side.
	AdminSessionID string `json:"admin_session_id,omitempty"`
	// AdminFlash is a one-time dashboard message. It travels in the encrypted
	// session, not the URL, so a crafted link cannot plant text in the banner.
	AdminFlash    string `json:"admin_flash,omitempty"`
	AdminFlashErr bool   `json:"admin_flash_err,omitempty"`
}

func getSession(r *http.Request) *SessionData {
	cookie, err := r.Cookie("session")
	if err != nil {
		return &SessionData{Language: getPreferredLanguage(r)}
	}

	decoded, err := decryptSession(cookie.Value)
	if err != nil {
		return &SessionData{Language: getPreferredLanguage(r)}
	}

	var data SessionData
	if err := json.Unmarshal(decoded, &data); err != nil {
		return &SessionData{Language: getPreferredLanguage(r)}
	}
	return &data
}

// saveSession writes the session cookie. SameSite=Lax keeps it off
// cross-site subrequests; Secure is set for TLS requests (see cookieSecure).
func saveSession(w http.ResponseWriter, r *http.Request, data *SessionData) {
	bytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	encrypted, err := encryptSession(bytes)
	if err != nil {
		log.Printf("Session encryption failed: %v", err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    encrypted,
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func encryptSession(plaintext []byte) (string, error) {
	block, err := aes.NewCipher(sessionKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.RawURLEncoding.EncodeToString(ciphertext), nil
}

func decryptSession(ciphertextStr string) ([]byte, error) {
	ciphertext, err := base64.RawURLEncoding.DecodeString(ciphertextStr)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(sessionKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce := ciphertext[:nonceSize]
	actualCiphertext := ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, actualCiphertext, nil)
}

func getPreferredLanguage(r *http.Request) string {
	// Check query param first
	if l := r.URL.Query().Get("lang"); l == "de" || l == "en" {
		return l
	}
	accept := r.Header.Get("Accept-Language")
	if strings.Contains(accept, "en") {
		return "en"
	}
	return "de"
}
