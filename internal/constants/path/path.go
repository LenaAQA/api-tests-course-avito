package path

import "fmt"

const (
	AuthLoginPath = "/auth/login"

	MyAdvertisementsPath = "/my/advertisements"

	AdvertisementPath = "/advertisement"

	AdvertisementsPath = "/advertisements"
)

func AdvertisementPhotos(id string) string {
	return fmt.Sprintf("/advertisements/%s/photos", id)
}
