package api

import (
	"io"
	"net/http"
)

type HeaderRequest struct {
	Name  string
	Value string
}

func MakeRequest(method string, reqUrl string, body io.Reader, header []HeaderRequest) (*http.Response, error) {
	req, err := http.NewRequest(method, reqUrl, body)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(header); i++ {
		req.Header.Add(header[i].Name, header[i].Value)
	}
	response, err := http.DefaultClient.Do(req)
	if response == nil || err != nil {
		return nil, err
	}
	return response, nil
}