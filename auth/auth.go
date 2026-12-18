package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	issuer       = "ClickToAddSebtitle"
	accountName  = "admin"
	adminSubject = "admin"
	TokenTTL     = time.Hour
)

type Auth struct {
	totpKey *otp.Key
	jwtKey  []byte

	mu           sync.Mutex
	lastUsedStep uint64
}

type storedSecrets struct {
	TOTPURL string `json:"totp_url"`
	JWTKey  string `json:"jwt_key"`
}

// Load reads the admin secrets from path, creating them if the file does not exist.
// created reports whether new secrets were generated.
func Load(path string) (a *Auth, created bool, err error) {
	data, err := os.ReadFile(path)
	if err == nil {
		a, err = parse(data)
		return a, false, err
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, false, fmt.Errorf("reading secrets file: %w", err)
	}

	a, err = generate()
	if err != nil {
		return nil, false, err
	}
	if err := a.save(path); err != nil {
		return nil, false, err
	}
	return a, true, nil
}

func parse(data []byte) (*Auth, error) {
	var s storedSecrets
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing secrets file: %w", err)
	}
	key, err := otp.NewKeyFromURL(s.TOTPURL)
	if err != nil {
		return nil, fmt.Errorf("parsing TOTP URL: %w", err)
	}
	jwtKey, err := base64.StdEncoding.DecodeString(s.JWTKey)
	if err != nil || len(jwtKey) < 32 {
		return nil, errors.New("invalid JWT key in secrets file")
	}
	return &Auth{totpKey: key, jwtKey: jwtKey}, nil
}

func generate() (*Auth, error) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: issuer, AccountName: accountName})
	if err != nil {
		return nil, fmt.Errorf("generating TOTP key: %w", err)
	}
	jwtKey := make([]byte, 64)
	if _, err := rand.Read(jwtKey); err != nil {
		return nil, fmt.Errorf("generating JWT key: %w", err)
	}
	return &Auth{totpKey: key, jwtKey: jwtKey}, nil
}

func (a *Auth) save(path string) error {
	data, err := json.MarshalIndent(storedSecrets{
		TOTPURL: a.totpKey.URL(),
		JWTKey:  base64.StdEncoding.EncodeToString(a.jwtKey),
	}, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("creating secrets directory: %w", err)
		}
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writing secrets file: %w", err)
	}
	return nil
}

// OTPAuthURL returns the otpauth:// URL for enrolling an authenticator app.
func (a *Auth) OTPAuthURL() string {
	return a.totpKey.URL()
}

// ValidateCode checks a TOTP code, allowing one step of clock skew.
// Each time step can only be used once to prevent replaying a captured code.
func (a *Auth) ValidateCode(code string) bool {
	period := a.totpKey.Period()
	opts := totp.ValidateOpts{
		Period:    uint(period),
		Digits:    a.totpKey.Digits(),
		Algorithm: a.totpKey.Algorithm(),
	}
	current := uint64(time.Now().Unix()) / period

	a.mu.Lock()
	defer a.mu.Unlock()

	for _, step := range []uint64{current - 1, current, current + 1} {
		expected, err := totp.GenerateCodeCustom(a.totpKey.Secret(), time.Unix(int64(step*period), 0), opts)
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			if step <= a.lastUsedStep {
				return false
			}
			a.lastUsedStep = step
			return true
		}
	}
	return false
}

// IssueToken creates a signed admin JWT.
func (a *Auth) IssueToken() (string, time.Time, error) {
	now := time.Now()
	expires := now.Add(TokenTTL)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   adminSubject,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	})
	signed, err := token.SignedString(a.jwtKey)
	return signed, expires, err
}

// VerifyToken validates an admin JWT's signature, issuer, subject and expiry.
func (a *Auth) VerifyToken(tokenString string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(*jwt.Token) (any, error) {
		return a.jwtKey, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithSubject(adminSubject),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	return claims, nil
}
