package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
	"gorm.io/gorm/clause"

	"cphi-crawler/internal/config"
	"cphi-crawler/internal/database"
	"cphi-crawler/internal/model"
	"cphi-crawler/pkg/logger"
)

func main() {
	id := flag.Int64("id", 0, "exhibitor ID")
	rawURL := flag.String("url", "", "pharmasources homepage URL")
	flag.Parse()

	if *id == 0 || *rawURL == "" {
		log.Fatal("usage: product-crawler -id <exhibitor_id> -url <homepage_url>")
	}

	if !strings.Contains(*rawURL, "pharmasources.com") {
		log.Fatalf("skip: not a pharmasources URL: %s", *rawURL)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	l := logger.New(cfg.LogLevel)

	db, err := database.New(cfg.DB)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	productURL := strings.TrimRight(*rawURL, "/") + "/product"
	l.Infof("fetching %s", productURL)

	products, err := fetchProducts(productURL)
	if err != nil {
		log.Fatalf("fetch: %v", err)
	}

	if len(products) == 0 {
		l.Info("no products found")
		return
	}

	l.Infof("found %d products", len(products))

	now := time.Now()
	records := make([]model.ExhibitorProduct, 0, len(products))
	for _, p := range products {
		records = append(records, model.ExhibitorProduct{
			ID:          p.ID,
			ExhibitorID: *id,
			Name:        p.Name,
			CrawledAt:   now,
		})
	}

	result := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&records)

	if result.Error != nil {
		log.Fatalf("save: %v", result.Error)
	}

	l.Infof("inserted %d new products (skipped %d existing)", result.RowsAffected, int64(len(records))-result.RowsAffected)
}

type product struct {
	ID   int64
	Name string
}

func fetchProducts(url string) ([]product, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, err
	}

	ul := findNode(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == "ul" && hasClass(n, "company_pro_product")
	})
	if ul == nil {
		return nil, nil
	}

	var products []product
	for li := ul.FirstChild; li != nil; li = li.NextSibling {
		if li.Type != html.ElementNode || li.Data != "li" {
			continue
		}

		nameAnchor := findNode(li, func(c *html.Node) bool {
			return c.Type == html.ElementNode && c.Data == "a" && hasClass(c, "company_pro_pro_p")
		})
		sendAnchor := findNode(li, func(c *html.Node) bool {
			return c.Type == html.ElementNode && c.Data == "a" && hasClass(c, "company_pro_pro_send")
		})

		if nameAnchor == nil || sendAnchor == nil {
			continue
		}

		name := ""
		if nameAnchor.FirstChild != nil && nameAnchor.FirstChild.Type == html.TextNode {
			name = strings.TrimSpace(nameAnchor.FirstChild.Data)
		}
		id := attrInt64(sendAnchor, "data-id")

		if name != "" && id > 0 {
			products = append(products, product{ID: id, Name: name})
		}
	}

	return products, nil
}

func findNode(root *html.Node, match func(*html.Node) bool) *html.Node {
	queue := []*html.Node{root}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if match(n) {
			return n
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			queue = append(queue, c)
		}
	}
	return nil
}

func hasClass(n *html.Node, cls string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" {
			for _, c := range strings.Fields(a.Val) {
				if c == cls {
					return true
				}
			}
		}
	}
	return false
}

func attrInt64(n *html.Node, key string) int64 {
	for _, a := range n.Attr {
		if a.Key == key {
			var v int64
			fmt.Sscanf(a.Val, "%d", &v)
			return v
		}
	}
	return 0
}
