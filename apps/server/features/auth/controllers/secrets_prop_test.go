package controllers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/mailer"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// stubVerifier accepts any bearer token and maps it to a fixed user id.
type stubVerifier struct{ userID string }

func (s stubVerifier) VerifyAccessToken(string) (string, error) { return s.userID, nil }

func secretsPost(h http.HandlerFunc, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(b)))
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// Feature: user-auth-and-skills, Property 8: Responses never expose secrets
// **Validates: Requirements 8.11, 13.3**
func TestSecretsPropResponsesNeverExposeSecrets(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		repo := fakerepo.New()
		svc := services.NewAuthService(
			repo,
			password.NewHasher(4),
			token.NewIssuer([]byte("test-secret-test-secret-test-secret"), 15*time.Minute, nil),
			mailer.NewLogMailer(nil),
			nil,
			services.Config{RefreshTokenTTL: 24 * time.Hour, ResetTokenTTL: 30 * time.Minute, BcryptCost: 4},
		)
		ctrl := controllers.NewAuthController(svc, false, time.Hour)

		plain := rapid.StringMatching(`[A-Za-z0-9]{12,30}`).Draw(rt, "token") +
			rapid.StringMatching(`[A-Za-z0-9 ]{0,30}`).Draw(rt, "rest")
		email := rapid.StringMatching(`[a-z0-9]{1,20}@[a-z]{1,10}\.[a-z]{2,3}`).Draw(rt, "email")
		signup := map[string]any{
			"first_name": rapid.StringMatching(`[A-Za-z]{1,50}`).Draw(rt, "first"),
			"last_name":  rapid.StringMatching(`[A-Za-z]{1,50}`).Draw(rt, "last"),
			"username":   rapid.StringMatching(`[A-Za-z0-9_.-]{3,30}`).Draw(rt, "username"),
			"email":      email,
			"password":   plain,
		}

		recs := map[string]*httptest.ResponseRecorder{}
		recs["signup"] = secretsPost(ctrl.SignUp, signup)
		if recs["signup"].Code != http.StatusCreated {
			rt.Fatalf("signup status %d: %s", recs["signup"].Code, recs["signup"].Body)
		}
		var env struct {
			Data struct {
				User         struct{ ID string } `json:"user"`
				RefreshToken string              `json:"refresh_token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(recs["signup"].Body.Bytes(), &env); err != nil {
			rt.Fatalf("decode signup: %v", err)
		}

		recs["signin"] = secretsPost(ctrl.SignIn, map[string]any{"email": email, "password": plain})
		recs["refresh"] = secretsPost(ctrl.Refresh, map[string]any{"refresh_token": env.Data.RefreshToken})

		meReq := httptest.NewRequest(http.MethodGet, "/", nil)
		meReq.Header.Set("Authorization", "Bearer stub")
		meRec := httptest.NewRecorder()
		middleware.Authenticate(stubVerifier{userID: env.Data.User.ID})(http.HandlerFunc(ctrl.Me)).ServeHTTP(meRec, meReq)
		recs["me"] = meRec

		stored, err := repo.GetByEmail(context.Background(), email)
		if err != nil {
			rt.Fatalf("stored user: %v", err)
		}
		if stored.PasswordHash == "" {
			rt.Fatal("stored hash is empty")
		}

		for name, rec := range recs {
			if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
				rt.Fatalf("%s status %d: %s", name, rec.Code, rec.Body)
			}
			body := rec.Body.String()
			if strings.Contains(body, "password_hash") {
				rt.Fatalf("%s response has password_hash key: %s", name, body)
			}
			if strings.Contains(body, stored.PasswordHash) {
				rt.Fatalf("%s response contains stored hash", name)
			}
			if strings.Contains(body, plain) {
				rt.Fatalf("%s response contains plain password", name)
			}
		}
	})
}
