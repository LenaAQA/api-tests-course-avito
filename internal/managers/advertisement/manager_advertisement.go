package advertisement

import (
	"testing"

	"api-tests-template/internal/client/http/advertisement"
	"api-tests-template/internal/helpers/httpresponse"
	"api-tests-template/internal/managers/advertisement/models"
)

func CreateAdvertisement(t *testing.T, token string, request models.CreateAdvertisementRequest, expectedStatusCode int,
) string {
	advertisementRawResponse := advertisement.HttpPostCreateAdvertisement(t, token, request)
	return httpresponse.Handle(t, advertisementRawResponse, expectedStatusCode)
}

func GetAdvertisementByID(t *testing.T, id string, expectedStatusCode int) string {
	advertisementRawResponse := advertisement.HttpGetAdvertisementByID(t, id)
	return httpresponse.Handle(t, advertisementRawResponse, expectedStatusCode)
}

func DeleteAdvertisement(t *testing.T, token string, id string, expectedStatusCode int) {
	advertisementRawResponse := advertisement.HttpDeleteAdvertisement(t, token, id)
	httpresponse.Handle(t, advertisementRawResponse, expectedStatusCode)
}
