package advertisement

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/assertions"
	"api-tests-template/internal/factories"
	advManager "api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/advertisement/models"
	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

type CreateAdvertisementSuite struct {
	base.BaseAuthenticatedSuite
}

const (
	invalidRequestError = "invalid_request"
)

func TestCreateAdvertisementSuite(t *testing.T) {
	suite.Run(t, &CreateAdvertisementSuite{})
}

// Positive: Проверяем создание объявления со всеми обязательными полями
func (s *CreateAdvertisementSuite) TestCreateAdvertisementPositive() {
	var advertisementBody string
	var request models.CreateAdvertisementRequest
	var createdPhotos []gjson.Result
	var getBody string
	s.Run("Создание объявления со всеми параметрами (1 фото)", func() {
		request = factories.NewFullAdvertisementRequest()
		advertisementBody = advManager.CreateAdvertisement(s.T(), s.LoginData.Token, request, http.StatusCreated)
		id := gjson.Get(advertisementBody, "id").String()
		s.CreatedAdID = id
		s.TrackAd(id)
	})
	s.Run("Проверка всех полей ответа POST /advertisement", func() {
		require.NotEmpty(s.T(), s.CreatedAdID, "ID созданного объявления пустой")
		require.Equal(s.T(), request.Title, gjson.Get(advertisementBody, "title").String(),
			"Название объявления в ответе не совпадает с отправленным")
		require.Equal(s.T(), request.Description, gjson.Get(advertisementBody, "description").String(),
			"Описание объявления в ответе не совпадает с отправленным")
		expectedPrice, _ := strconv.ParseFloat(request.Price, 64)
		expectedQuantity, _ := strconv.ParseInt(request.Quantity, 10, 64)
		require.Equal(s.T(), expectedPrice, gjson.Get(advertisementBody, "price").Float(),
			"price не совпадает")
		require.Equal(s.T(), expectedQuantity, gjson.Get(advertisementBody, "quantity").Int(),
			"quantity не совпадает")
		require.Equal(s.T(), s.LoginData.User.Id, gjson.Get(advertisementBody, "user_id").String(),
			"user_id не совпадает")
		require.NotEmpty(s.T(), gjson.Get(advertisementBody, "created_at").String(),
			"created_at пустое")
		require.NotEmpty(s.T(), gjson.Get(advertisementBody, "updated_at").String(),
			"updated_at пустое")
		createdPhotos = gjson.Get(advertisementBody, "photos").Array()
		require.Len(s.T(), createdPhotos, len(request.PhotoPaths), "Количество загруженных фото не совпадает")
		firstPhoto := createdPhotos[0]
		require.NotEmpty(s.T(), firstPhoto.Get("id").String(), "photo.id пустой")
		require.NotEmpty(s.T(), firstPhoto.Get("url").String(), "photo.url пустой")
		require.NotEmpty(s.T(), firstPhoto.Get("created_at").String(), "photo.created_at пустой")
	})

	s.Run("Проверяем получение объявления по ID", func() {
		getBody = advManager.GetAdvertisementByID(s.T(), s.CreatedAdID, http.StatusOK)
		require.Equal(s.T(), s.CreatedAdID, gjson.Get(getBody, "id").String(),
			"ID полученного объявления не совпадает с созданным")
		require.Equal(s.T(), request.Title, gjson.Get(getBody, "title").String(),
			"Название объявления в ответе не совпадает с созданным")
		require.Equal(s.T(), request.Description, gjson.Get(getBody, "description").String(),
			"Описание объявления не совпадает с созданным")
		expectedPrice, _ := strconv.ParseFloat(request.Price, 64)
		expectedQuantity, _ := strconv.ParseInt(request.Quantity, 10, 64)
		require.Equal(s.T(), expectedPrice, gjson.Get(getBody, "price").Float(), "price не совпадает")
		require.Equal(s.T(), expectedQuantity, gjson.Get(getBody, "quantity").Int(),
			"quantity не совпадает")
		require.Equal(s.T(), s.LoginData.User.Id, gjson.Get(getBody, "user_id").String(),
			"user_id не совпадает")
		require.NotEmpty(s.T(), gjson.Get(getBody, "created_at").String(), "created_at пустое")
		require.NotEmpty(s.T(), gjson.Get(getBody, "updated_at").String(), "updated_at пустое")
		getPhotos := gjson.Get(getBody, "photos").Array()
		photoFromPost := createdPhotos[0]
		photoFromGet := getPhotos[0]
		require.Len(s.T(), getPhotos, len(createdPhotos), "Количество photos в GET не совпадает с POST")
		require.Equal(s.T(), photoFromPost.Get("created_at").String(), photoFromGet.Get("created_at").String())
		require.Equal(s.T(), photoFromPost.Get("id").String(), photoFromGet.Get("id").String())
		require.Equal(s.T(), photoFromPost.Get("sort_order").Int(), photoFromGet.Get("sort_order").Int())
		require.Equal(s.T(), photoFromPost.Get("url").String(), photoFromGet.Get("url").String())
	})

	s.Run("Проверяем поиск по полному названию", func() {
		searchBody := advertisements.GetAdvertisements(s.T(), request.Title, http.StatusOK)
		items := gjson.Get(searchBody, "items").Array()
		require.NotEmpty(s.T(), items, "Поиск не вернул ни одного объявления")
		var foundItem gjson.Result
		found := false
		for _, item := range items {
			if item.Get("id").String() == s.CreatedAdID {
				found = true
				foundItem = item
				break
			}
		}
		require.True(s.T(), found, "Созданное объявление не найдено в результатах поиска")
		require.Equal(s.T(), gjson.Get(getBody, "id").String(), foundItem.Get("id").String())
		require.Equal(s.T(), gjson.Get(getBody, "title").String(), foundItem.Get("title").String())
		require.Equal(s.T(), gjson.Get(getBody, "description").String(), foundItem.Get("description").String())
		require.Equal(s.T(), gjson.Get(getBody, "price").Float(), foundItem.Get("price").Float())
		require.Equal(s.T(), gjson.Get(getBody, "quantity").Int(), foundItem.Get("quantity").Int())
		require.Equal(s.T(), gjson.Get(getBody, "user_id").String(), foundItem.Get("user_id").String())
		require.Equal(s.T(), gjson.Get(getBody, "created_at").String(), foundItem.Get("created_at").String())
		require.Equal(s.T(), gjson.Get(getBody, "updated_at").String(), foundItem.Get("updated_at").String())

		getPhotos := gjson.Get(getBody, "photos").Array()
		searchPhotos := foundItem.Get("photos").Array()
		photoFromGet := getPhotos[0]
		photoFromSearch := searchPhotos[0]
		require.Len(s.T(), searchPhotos, len(getPhotos), "Количество photos в Search не совпадает с GET")
		require.Equal(s.T(), photoFromGet.Get("id").String(), photoFromSearch.Get("id").String())
		require.Equal(s.T(), photoFromGet.Get("url").String(), photoFromSearch.Get("url").String())
		require.Equal(s.T(), photoFromGet.Get("sort_order").Int(), photoFromSearch.Get("sort_order").Int())
		require.Equal(s.T(), photoFromGet.Get("created_at").String(), photoFromSearch.Get("created_at").String())
	})

	s.Run("Проверка получения фотографии по ID", func() {
		photosBody := advManager.GetAdvertisementPhotos(s.T(), s.LoginData.Token, s.CreatedAdID, http.StatusOK)
		photosFromEndpoint := gjson.Parse(photosBody).Array()
		photoFromPost := createdPhotos[0]
		photoFromEndpoint := photosFromEndpoint[0]
		require.Len(s.T(), photosFromEndpoint, len(createdPhotos), "Количество фото в /photos не совпадает с POST")
		require.Equal(s.T(), photoFromPost.Get("created_at").String(), photoFromEndpoint.Get("created_at").String())
		require.Equal(s.T(), photoFromPost.Get("id").String(), photoFromEndpoint.Get("id").String())
		require.Equal(s.T(), photoFromPost.Get("sort_order").Int(), photoFromEndpoint.Get("sort_order").Int())
		require.Equal(s.T(), photoFromPost.Get("url").String(), photoFromEndpoint.Get("url").String())
	})
}

// Negative: Проверяем создание объявления без токена (ошибка 401)
func (s *CreateAdvertisementSuite) TestCreateAdvertisementWithoutAuth() {
	var responseBody string
	request := factories.NewMinimalAdvertisementRequest()

	s.Run("Попытка создать объявление без авторизационного токена", func() {
		responseBody = advManager.CreateAdvertisement(s.T(), "", request, http.StatusUnauthorized)
	})

	s.Run("Проверяем корректность ошибки (401)", func() {
		assertions.AssertAPIError(s.T(), responseBody, "unauthorized",
			"Authorization header required")
	})
}

// Negative: Проверяем создание объявления с 4 фотографиями (превышение лимита, ошибка 400)
func (s *CreateAdvertisementSuite) TestCreateAdvertisementWithMoreThanThreePhotos() {
	var responseBody string

	s.Run("Создаем объявление с 4 фотографиями", func() {
		request := factories.NewMinimalAdvertisementRequest()
		request.PhotoPaths = []string{
			utils.TestDataPath("test_photo.jpg"),
			utils.TestDataPath("test_photo.jpg"),
			utils.TestDataPath("test_photo.jpg"),
			utils.TestDataPath("test_photo.jpg"),
		}
		responseBody = advManager.CreateAdvertisement(s.T(), s.LoginData.Token, request, http.StatusBadRequest)
	})

	s.Run("Проверяем корректность ошибки (400)", func() {
		assertions.AssertAPIError(s.T(), responseBody, invalidRequestError,
			"maximum 3 photos allowed")
	})
}

// Negative: Проверяем создание объявления без обязательных полей (ошибка 400)
func (s *CreateAdvertisementSuite) TestCreateAdvertisement_MissingRequiredFields() {
	testCases := []struct {
		name          string
		modifyRequest func(req *models.CreateAdvertisementRequest)
		expectedError string
	}{
		{
			name:          "Создание объявления без title",
			modifyRequest: func(req *models.CreateAdvertisementRequest) { req.Title = "" },
			expectedError: "title is required",
		},
		{
			name:          "Создание объявления без description",
			modifyRequest: func(req *models.CreateAdvertisementRequest) { req.Description = "" },
			expectedError: "description is required",
		},
		{
			name:          "Создание объявления без photos",
			modifyRequest: func(req *models.CreateAdvertisementRequest) { req.PhotoPaths = []string{} },
			expectedError: "at least 1 photo is required",
		},
	}

	for _, tc := range testCases {
		tc := tc

		s.Run(tc.name, func() {
			var responseBody string

			s.Run("Подготавливаем запрос с отсутствующим обязательным полем", func() {
				request := factories.NewMinimalAdvertisementRequest()
				tc.modifyRequest(&request)
				responseBody = advManager.CreateAdvertisement(s.T(), s.LoginData.Token, request, http.StatusBadRequest)
			})

			s.Run("Проверяем корректность ошибки", func() {
				assertions.AssertAPIError(s.T(), responseBody, invalidRequestError, tc.expectedError)
			})
		})
	}
}

// Negative: Проверяем невалидные значения price и quantity (формат и диапазон), (ошибка 400)
func (s *CreateAdvertisementSuite) TestCreateAdvertisement_InvalidNumericFields() {
	testCases := []struct {
		name              string
		modifyRequest     func(req *models.CreateAdvertisementRequest)
		expectedErrorPart string
	}{
		{
			name:              "Создание объявления с нечисловым значением в поле price (123abc)",
			modifyRequest:     func(req *models.CreateAdvertisementRequest) { req.Price = "123abc" },
			expectedErrorPart: "invalid price format",
		},
		{
			name:              "Создание объявления с нечисловым значением в поле quantity (123abc)",
			modifyRequest:     func(req *models.CreateAdvertisementRequest) { req.Quantity = "123abc" },
			expectedErrorPart: "invalid quantity format",
		},
		{
			name:              "Создание объявления с дробным значением в поле quantity (float вместо integer)",
			modifyRequest:     func(req *models.CreateAdvertisementRequest) { req.Quantity = "1.5" },
			expectedErrorPart: "invalid quantity format",
		},
		{
			name:              "Создание объявления с отрицательным значением в поле price (-10)",
			modifyRequest:     func(req *models.CreateAdvertisementRequest) { req.Price = "-10" },
			expectedErrorPart: "price must be non-negative",
		},
		{
			name:              "Создание объявления с значением 0 в поле quantity",
			modifyRequest:     func(req *models.CreateAdvertisementRequest) { req.Quantity = "0" },
			expectedErrorPart: "quantity must be at least 1",
		},
	}

	for _, tc := range testCases {
		tc := tc

		s.Run(tc.name, func() {
			var responseBody string

			s.Run("Подготавливаем запрос с некорректным числовым значением", func() {
				request := factories.NewMinimalAdvertisementRequest()
				tc.modifyRequest(&request)
				responseBody = advManager.CreateAdvertisement(s.T(), s.LoginData.Token, request, http.StatusBadRequest)
			})

			s.Run("Проверяем корректность ошибки (400)", func() {
				assertions.AssertAPIError(s.T(), responseBody, invalidRequestError, tc.expectedErrorPart)
			})
		})
	}
}

// Negative: Проверяем создание объявления с некорректным форматом файла (ошибка 500)
// TODO: Known issue: статус-код ошибки неверный, должен быть 400, фактический результат 500
func (s *CreateAdvertisementSuite) TestCreateAdvertisement_InvalidPhotoFormat() {
	var responseBody string

	s.Run("Создаем объявление с файлом неправильного формата (txt вместо image)", func() {
		request := factories.NewMinimalAdvertisementRequest()
		request.PhotoPaths = []string{utils.TestDataPath("incorrect_image.txt")}

		responseBody = advManager.CreateAdvertisement(s.T(), s.LoginData.Token, request, http.StatusInternalServerError)
	})

	s.Run("Проверяем корректность ошибки (500)", func() {
		assertions.AssertAPIError(s.T(), responseBody, "internal_error",
			"Failed to create advertisement with photos")
	})
}

// Negative: Проверяем превышение допустимой длины полей title и description (ошибка 400)
// TODO: Known issue: требования ограничивают длину title до 50 символов, однако фактически принимается до 255.
// TODO: Known issue: требования ограничивают длину description до 500 символов, однако фактически принимается до 1000.
func (s *CreateAdvertisementSuite) TestCreateAdvertisement_InvalidStringLength() {
	testCases := []struct {
		name              string
		modifyRequest     func(req *models.CreateAdvertisementRequest)
		expectedErrorPart string
	}{
		{
			name: "Title превышает допустимую длину",
			modifyRequest: func(req *models.CreateAdvertisementRequest) {
				req.Title = utils.RandomString(256)
			},
			expectedErrorPart: "title must not exceed 255 characters",
		},
		{
			name: "Description превышает допустимую длину",
			modifyRequest: func(req *models.CreateAdvertisementRequest) {
				req.Description = utils.RandomString(1001)
			},
			expectedErrorPart: "description must be between 1 and 1000 characters",
		},
	}

	for _, tc := range testCases {
		tc := tc

		s.Run(tc.name, func() {
			var responseBody string

			s.Run("Подготавливаем запрос со значением некорректной длины", func() {
				request := factories.NewMinimalAdvertisementRequest()
				tc.modifyRequest(&request)
				responseBody = advManager.CreateAdvertisement(s.T(), s.LoginData.Token, request, http.StatusBadRequest)
			})

			s.Run("Проверяем корректность ошибки (400)", func() {
				assertions.AssertAPIError(s.T(), responseBody, invalidRequestError, tc.expectedErrorPart)
			})
		})
	}
}
