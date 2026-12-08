// Package routes maps the auth feature's endpoints to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/controllers"
)

const (
	signUpPattern         = "/api/v1/auth/signup"
	signInPattern         = "/api/v1/auth/signin"
	refreshPattern        = "/api/v1/auth/refresh"
	forgotPasswordPattern = "/api/v1/auth/forgot-password"
	resetPasswordPattern  = "/api/v1/auth/reset-password"
	changePasswordPattern = "/api/v1/auth/change-password"
	signOutPattern        = "/api/v1/auth/signout"
	mePattern             = "/api/v1/auth/me"
)

// Register maps the eight auth routes to controller methods. The public POST
// routes (signup, signin, refresh, forgot-password, reset-password) are
// wrapped with the public middleware; signout (POST), change-password (POST) and me (GET) are wrapped
// with the protected middleware. The first middleware in each list is
// outermost, so it also guards the 405 answers. Any other method gets a 405
// envelope with an Allow header.
func Register(mux *http.ServeMux, c *controllers.AuthController, public, protected []middleware.Middleware) {
	post := func(h http.HandlerFunc) http.Handler {
		return dispatch(http.MethodPost, map[string]http.HandlerFunc{http.MethodPost: h})
	}
	get := func(h http.HandlerFunc) http.Handler {
		return dispatch(http.MethodGet, map[string]http.HandlerFunc{http.MethodGet: h})
	}

	mux.Handle(signUpPattern, middleware.Chain(post(c.SignUp), public...))
	mux.Handle(signInPattern, middleware.Chain(post(c.SignIn), public...))
	mux.Handle(refreshPattern, middleware.Chain(post(c.Refresh), public...))
	mux.Handle(forgotPasswordPattern, middleware.Chain(post(c.ForgotPassword), public...))
	mux.Handle(resetPasswordPattern, middleware.Chain(post(c.ResetPassword), public...))
	mux.Handle(signOutPattern, middleware.Chain(post(c.SignOut), protected...))
	mux.Handle(changePasswordPattern, middleware.Chain(post(c.ChangePassword), protected...))
	mux.Handle(mePattern, middleware.Chain(get(c.Me), protected...))
}

func dispatch(allow string, handlers map[string]http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, ok := handlers[r.Method]
		if !ok {
			w.Header().Set("Allow", allow)
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		h(w, r)
	})
}
