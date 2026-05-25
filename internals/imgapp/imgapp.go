package imgapp

import (
    "net/http"
    "io"
)


func ImgAppGenerator () (io.ReadCloser, string, error) {

    var client = &http.Client{}

    url := "https://api.nekosapi.com/v4/images/random/file?rating=safe,"

    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return nil, "", err
    }

    resp, err := client.Do(req)
    if err != nil {
        return nil, "", err
    }

    return resp.Body, resp.Header.Get("Content-Type"), nil

}
