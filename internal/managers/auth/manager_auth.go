package auth

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/auth"
	"api-tests-template/internal/helpers/httpresponse"
	"api-tests-template/internal/managers/auth/models"
)

func Login(t *testing.T, username, password string) models.LoginOkResponse {
	require.NotEmpty(t, username, "Отсутствует логин пользователя")
	require.NotEmpty(t, password, "Отсутствует пароль пользователя")

	request := models.LoginRequest{
		Email:    username,
		Password: password,
	}

	loginRawResponse := auth.HttpPostAuthLogin(t, request)

	body := httpresponse.Handle(t, loginRawResponse, 200)

	var loginResponse models.LoginOkResponse
	err := json.Unmarshal([]byte(body), &loginResponse)
	require.NoError(t, err)

	return loginResponse
}
