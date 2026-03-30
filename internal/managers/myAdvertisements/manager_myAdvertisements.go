package myAdvertisements

import (
	"testing"

	"api-tests-template/internal/client/http/myAdvertisements"
	"api-tests-template/internal/helpers/httpresponse"
)

func GetMyAdvertisements(t *testing.T, token string, expectedStatusCode int) string {
	MyAdvertisementRawResponse := myAdvertisements.HttpGetMyAdvertisements(t, token)

	return httpresponse.Handle(t, MyAdvertisementRawResponse, expectedStatusCode)
}
