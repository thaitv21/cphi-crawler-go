package cphi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const apiURL = "https://exhibitors.cphi-china.cn/api/front/index"

type Client struct {
	http    *http.Client
	cookies string
}

func NewClient(cookies string) *Client {
	return &Client{
		http:    &http.Client{Timeout: 30 * time.Second},
		cookies: cookies,
	}
}

func (c *Client) FetchPage(page, limit int) (*ListResponse, error) {
	body := url.Values{
		"page":     {strconv.Itoa(page)},
		"limit":    {strconv.Itoa(limit)},
		"exhitor":  {"shanghai"},
	}

	req, err := http.NewRequest(http.MethodPost, apiURL, strings.NewReader(body.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Origin", "https://exhibitors.cphi-china.cn")
	req.Header.Set("Referer", "https://exhibitors.cphi-china.cn/shanghai?language=en")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36")
	req.Header.Set("Cookie", c.cookies)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch page %d: %w", page, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d on page %d", resp.StatusCode, page)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result ListResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("decode page %d: %w", page, err)
	}

	return &result, nil
}
