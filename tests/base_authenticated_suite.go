package tests

import (
	"net/http"
	"os"

	"github.com/stretchr/testify/suite"

	advManager "api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"
)

// BaseAuthenticatedSuite - базовый suite для тестов,
// требующих авторизации пользователя и автоматической очистки созданного объявления.
type BaseAuthenticatedSuite struct {
	suite.Suite
	LoginData    authModels.LoginOkResponse
	CreatedAdID  string
	CreatedAdIDs []string
}

func (s *BaseAuthenticatedSuite) TrackAd(id string) {
	if id != "" {
		s.CreatedAdIDs = append(s.CreatedAdIDs, id)
	}
}

func (s *BaseAuthenticatedSuite) SetupSuite() {
	SetupSuite()

	Precondition("Авторизация пользователя с кредами из переменных окружения и получение токена авторизации")
	s.LoginData = auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
}

func (s *BaseAuthenticatedSuite) TearDownTest() {
	for _, id := range s.CreatedAdIDs {
		Postcondition("Удаление созданного объявления пользователя")
		advManager.DeleteAdvertisement(s.T(), s.LoginData.Token, id, http.StatusNoContent)
	}
	s.CreatedAdIDs = nil
	s.CreatedAdID = ""
}

func (s *BaseAuthenticatedSuite) TearDownSuite() {
	TearDownSuite()
}
