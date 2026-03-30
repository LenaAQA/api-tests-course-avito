package myAdvertisement

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/assertions"
	"api-tests-template/internal/factories"
	advManager "api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/myAdvertisements"
	base "api-tests-template/tests"
)

type MyAdvertisementsSuite struct {
	base.BaseAuthenticatedSuite
}

func TestMyAdvertisementsSuite(t *testing.T) {
	suite.Run(t, &MyAdvertisementsSuite{})
}

// Positive: Проверяем получение собственных объявлений в профиле
func (s *MyAdvertisementsSuite) TestGetMyAdvertisementsPositive() {
	var advertisementsBody string

	s.Run("Создаем объявление как предусловие", func() {
		request := factories.NewMinimalAdvertisementRequest()
		body := advManager.CreateAdvertisement(s.T(), s.LoginData.Token, request, http.StatusCreated)
		id := gjson.Get(body, "id").String()
		require.NotEmpty(s.T(), id, "ID созданного объявления пустой")
		s.CreatedAdID = id
		s.TrackAd(id)
	})

	s.Run("Получаем список собственных объявлений", func() {
		advertisementsBody = myAdvertisements.GetMyAdvertisements(s.T(), s.LoginData.Token, http.StatusOK)
	})

	var items gjson.Result
	s.Run("Проверяем, что у нас есть несколько добавленных ранее объявлений", func() {
		items = gjson.Get(advertisementsBody, "items")
		require.NotEmpty(s.T(), items.Array())
	})

	s.Run("Проверяем, что наши объявления имеют принадлежность к нашему пользователю и объявления имеют НЕ пустые параметры", func() {
		for _, item := range items.Array() {
			require.Equal(s.T(), s.LoginData.User.Id, gjson.Get(item.String(), "user_id").String(), "user_id не совпадает")

			require.NotEmpty(s.T(), gjson.Get(item.String(), "id").String(), "id пустое")
			require.NotEmpty(s.T(), gjson.Get(item.String(), "created_at").String(), "created_at пустое")
			require.NotEmpty(s.T(), gjson.Get(item.String(), "updated_at").String(), "updated_at пустое")
			require.Greater(s.T(), len(gjson.Get(item.String(), "title").String()), 0, "Название пустое")
			require.Greater(s.T(), len(gjson.Get(item.String(), "description").String()), 0, "Описание пустое")
			require.True(s.T(), len(gjson.Get(item.String(), "photos").Array()) > 0, "Присутствуют пустые фотографии")
		}
	})
}

// Negative: Проверяем 401 ошибку при попытке получить собственные объявления без токена
func (s *MyAdvertisementsSuite) TestGetMyAdvertisementsIncorrectToken() {
	var advertisementsBody string
	s.Run("Получаем список собственных объявлений с неправильным авторизационным токеном", func() {
		advertisementsBody = myAdvertisements.GetMyAdvertisements(s.T(), "incorrect_token", http.StatusUnauthorized)
	})

	s.Run("Проверяем, что показывается правильная ошибка", func() {
		assertions.AssertAPIError(s.T(), advertisementsBody, "unauthorized",
			"Invalid or expired token")
	})
}
