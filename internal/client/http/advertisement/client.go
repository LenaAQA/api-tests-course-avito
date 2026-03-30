package advertisement

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	createAdModels "api-tests-template/internal/managers/advertisement/models"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

func HttpPostCreateAdvertisement(
	t *testing.T,
	token string,
	request createAdModels.CreateAdvertisementRequest,
) *http.Response {
	reqBuilder := apiRunner.GetRunner().Auth(token).Create().Post(path.AdvertisementPath)

	if request.Title != "" {
		reqBuilder = reqBuilder.MultipartFormData("title", request.Title)
	}

	if request.Description != "" {
		reqBuilder = reqBuilder.MultipartFormData("description", request.Description)
	}

	if request.Price != "" {
		reqBuilder = reqBuilder.MultipartFormData("price", request.Price)
	}

	if request.Quantity != "" {
		reqBuilder = reqBuilder.MultipartFormData("quantity", request.Quantity)
	}

	if len(request.PhotoPaths) > 0 {
		for _, photoPath := range request.PhotoPaths {
			if photoPath != "" {
				reqBuilder = reqBuilder.MultipartFile("photos", photoPath)
			}
		}
	}

	return reqBuilder.Expect(t).End().Response
}

func HttpGetAdvertisementByID(t *testing.T, id string) *http.Response {
	return apiRunner.GetRunner().Create().Get(path.AdvertisementPath).
		Query("id", id).
		Expect(t).
		End().Response
}

func HttpDeleteAdvertisement(t *testing.T, token string, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Delete(path.AdvertisementPath).Query("id", id).
		Expect(t).
		End().Response
}
