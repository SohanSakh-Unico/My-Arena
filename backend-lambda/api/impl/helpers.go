package impl

import (
	"errors"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"net/http"
)

type HttpError struct {
	Cause      error
	StatusCode int
}

func (e HttpError) Error() string {
	return e.Cause.Error()
}

func returnError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	tgt := &HttpError{}
	if errors.Is(err, tgt) {
		status = tgt.StatusCode
		err = tgt.Cause
	}
	http.Error(w, fmt.Sprintf("Error handling request: %v", err), status)
}

func httpError(status int, pat string, args ...interface{}) error {
	return &HttpError{
		StatusCode: status,
		Cause:      fmt.Errorf(pat, args...),
	}
}

func wrap(w http.ResponseWriter, f func() error) {
	err := f()
	if err != nil {
		returnError(w, err)
	}
}

func getUserOrDie(r *http.Request) (*auth.UserInfo, error) {
	userInfo := auth.GetAuthenticatedUser(r.Context())
	if userInfo == nil {
		return nil, httpError(401, "User not authenticated")
	}
	return userInfo, nil
}
