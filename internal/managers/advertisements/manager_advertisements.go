package advertisements

import (
	"testing"

	"api-tests-template/internal/client/http/advertisements"
	"api-tests-template/internal/helpers/httpresponse"
)

func GetAdvertisements(t *testing.T, search string, expectedStatusCode int) string {
	advertisementRawResponse := advertisements.HttpGetAdvertisements(t, search)
	return httpresponse.Handle(t, advertisementRawResponse, expectedStatusCode)
}
