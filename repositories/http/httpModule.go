package repositories_http

import (
	"net/http"
	"slices"

	"staf.com.br/morpheus/entities"
)

func GetFromURL(url string, headers []entities.RequestHeader) (*http.Response, error) {
	http.DefaultClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		return nil, err
	}

	for _, header := range headers {
		req.Header.Add(header.Key, header.Value)
	}

	response, err := http.DefaultClient.Do(req)
	if err != nil || response == nil || response.StatusCode != http.StatusOK {
		return nil, err
	}

	return response, nil
}

func GetFromUrlWithRetry(url string, headers []entities.RequestHeader, retry int) (*http.Response, error) {

	var INVALID_RETRY_STATUS = []int{
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
		http.StatusMethodNotAllowed,
		http.StatusTooManyRequests,
		http.StatusTooEarly,
	}

	for {
		retry--
		res, err := GetFromURL(url, headers)
		if res == nil || err == nil || retry <= 0 || slices.Contains(INVALID_RETRY_STATUS, res.StatusCode) {
			return res, err
		}
	}

}
