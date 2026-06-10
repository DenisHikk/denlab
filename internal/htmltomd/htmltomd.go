package htmltomd

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/JohannesKaufmann/html-to-markdown"
	"github.com/PuerkitoBio/goquery"
)

type MD struct {
	Title string
	Content string
}

func HTMLToMd(url string) (*MD, error) {
	slog.Info("Get url", "URL", url)
	html, err := getContentFromURL(url)
	if err != nil {
		slog.Error("error while get content", "err", err)
		return nil, err
	}
	// tm-article-presenter__content tm-article-presenter__content_narrow
	articleBody := html.Find(".tm-article-presenter__content")
	if articleBody.Length() == 0 {
		slog.Error("Empty data")
		return nil, errors.New("empty data")
	}

	slog.Info("Get length", "length", articleBody.Length())

	title := strings.TrimSpace(articleBody.Find("h1.tm-title").Text())

	slog.Info("Get title", "title", title)

	converter := md.NewConverter("https://habr.com", true, nil)

	htmlContent, err := articleBody.Html()
	if err != nil {
		slog.Error("Error with get html")
		return nil, errors.New("Error get html")
	}

	markdownText, err := converter.ConvertString(htmlContent)
	if err != nil {
		slog.Error("Error while convert data")
		return nil, errors.New("Error convert data")
	}

	return &MD {
		Title: title,
		Content: markdownText,
	}, nil
}

func getContentFromURL(url string) (*goquery.Document, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("error while get page")
	}

	rawHTML, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, errors.New("error get content from page")
	}

	return rawHTML, nil
}
