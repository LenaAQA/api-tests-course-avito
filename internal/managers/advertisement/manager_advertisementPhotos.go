package advertisement

import (
	"testing"

	"api-tests-template/internal/client/http/advertisementPhotos"
	"api-tests-template/internal/helpers/httpresponse"
)

func GetAdvertisementPhotos(t *testing.T, token string, id string, expectedStatusCode int) string {
	advertisementRawResponse := advertisementPhotos.HttpGetAdvertisementPhotos(t, token, id)
	return httpresponse.Handle(t, advertisementRawResponse, expectedStatusCode)
}
