package factories

import (
	"api-tests-template/internal/managers/advertisement/models"
	"api-tests-template/internal/utils"
)

func NewFullAdvertisementRequest() models.CreateAdvertisementRequest {
	random := utils.RandomString(8)

	return models.CreateAdvertisementRequest{
		Title:       "Test advertisement " + random,
		Description: "Test description " + random,
		Price:       "1000",
		Quantity:    "5",
		PhotoPaths:  []string{utils.TestDataPath("test_photo.jpg")},
	}
}

func NewMinimalAdvertisementRequest() models.CreateAdvertisementRequest {
	random := utils.RandomString(8)

	return models.CreateAdvertisementRequest{
		Title:       "Test advertisement " + random,
		Description: "Test description " + random,
		PhotoPaths:  []string{utils.TestDataPath("test_photo.jpg")},
	}
}
