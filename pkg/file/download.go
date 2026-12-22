package file

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ErrMapTypeUnavailable means Google doesn't offer the requested map type to this
// account. Satellite and hybrid are unavailable to accounts billed in the EEA:
// https://developers.google.com/maps/comms/eea/maps-static
var ErrMapTypeUnavailable = errors.New("map type is not available for this Google account's region")

var httpClient = &http.Client{Timeout: 15 * time.Second}

// DownloadImage The function downloads the image from the given URL
func DownloadImage(URL string) (string, error) {
	//Get the response bytes from the url
	response, err := httpClient.Get(URL)
	if err != nil {
		// url.Error includes the full URL, and with it the API key. Callers log
		// this error, so return only the underlying cause.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return "", urlErr.Err
		}
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		if strings.Contains(string(body), "not available for your account and region") {
			return "", ErrMapTypeUnavailable
		}
		return "", errors.New("received non 200 response code from Google maps static API")
	}
	// Create an empty file
	file, err := os.Create(GetFilename())
	if err != nil {
		return "", err
	}
	defer file.Close()
	//Write the bytes to the file
	_, err = io.Copy(file, response.Body)
	if err != nil {
		file.Close()
		DeleteFile(file.Name())
		return "", err
	}
	return file.Name(), nil
}
