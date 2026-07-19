package raitingapp

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"fmt"
)

type AnimeResponse struct {
	Data []Anime `json:"data"`

	Pagination struct {
		HasNextPage bool `json:"has_next_page"`
	} `json:"pagination"`

	NextPage int
	Genre    string
}

type Anime struct {
	MalID    int    `json:"mal_id"`
	Title    string `json:"title"`
	Synopsis string `json:"synopsis"`
	Year     int    `json:"year"`
	Status   string `json:"status"`

	Images struct {
		JPG struct {
			ImageURL string `json:"image_url"`
		} `json:"jpg"`
	} `json:"images"`

	Trailer struct {
		EmbedURL string `json:"embed_url"`
	} `json:"trailer"`
}

func RaitingApp(genre string, page int) (*AnimeResponse, error) {

	url := "https://api.jikan.moe/v4/anime?genres=" +
	genre +
	"&type=tv" +
	"&order_by=start_date" +
	"&sort=desc" +
	"&limit=24" +
	"&page=" + strconv.Itoa(page)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	fmt.Println(url)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	fmt.Printf("Jikan API response: %s\n", resp.Status)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"Jikan API returned status: %s",
			 resp.Status,
		)
	}

	var animeData AnimeResponse

	err = json.NewDecoder(resp.Body).Decode(&animeData)
	if err != nil {
		return nil, err
	}

	animeData.NextPage = page + 1
	animeData.Genre = genre

	return &animeData, nil
}
