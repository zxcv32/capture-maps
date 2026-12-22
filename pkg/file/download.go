package file

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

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
