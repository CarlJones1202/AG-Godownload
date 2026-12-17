package services

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
)

const (
	indexxxBaseURL = "https://www.indexxx.com"
	indexxxMaxPage = 2 * 1024 * 1024
)

var (
	indexxxModelURLPattern = regexp.MustCompile(`(?i)^/m/([0-9A-Za-z-]+)/?$`)
	indexxxDashRun         = regexp.MustCompile(`-{2,}`)
	indexxxTitleSuffix     = regexp.MustCompile(`(?i)\s*[-|]\s*Indexxx\s*$`)
	indexxxNumericID       = regexp.MustCompile(`^\d{3,}$`)
	indexxxDatePrefix      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\s*`)
	indexxxSiteCount       = regexp.MustCompile(`(?i)^(.{2,60}?)[\s(|–—-]*(\d{1,4})\s*sets?\b(?:[,:;|\-]?\s*)(.*)$`)
)

type IndexxxModel struct {
	Name      string
	Slug      string
	Aliases   []string
	SourceURL string
	Links     []IndexxxLink
	Sites     []IndexxxSiteRef
}

type IndexxxLink struct {
	Site   string
	URL    string
	Handle string
}

type IndexxxSiteRef struct {
	Site     string
	Host     string
	SetCount int
	Details  []string
}

func IsIndexxxURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	return host == "indexxx.com" || host == "www.indexxx.com"
}

func fetchIndexxxDocument(targetURL string) (*goquery.Document, error) {
	if !IsIndexxxURL(targetURL) {
		return nil, fmt.Errorf("Indexxx URL must use HTTPS and stay on indexxx.com")
	}

	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; AG-Godownload/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := GetHTTPClient(targetURL).Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Indexxx: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Indexxx returned HTTP status %d", resp.StatusCode)
	}
	if resp.Request != nil && !IsIndexxxURL(resp.Request.URL.String()) {
		return nil, fmt.Errorf("Indexxx redirected outside the allowed host")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, indexxxMaxPage+1))
	if err != nil {
		return nil, fmt.Errorf("failed reading Indexxx response: %w", err)
	}
	if len(body) > indexxxMaxPage {
		return nil, fmt.Errorf("Indexxx response exceeds the %d-byte limit", indexxxMaxPage)
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("Indexxx returned invalid HTML: %w", err)
	}
	return doc, nil
}

func normalizeIndexxxSlug(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			return r
		}
		return '-'
	}, name)
	name = indexxxDashRun.ReplaceAllString(strings.ToLower(name), "-")
	return strings.Trim(name, "-")
}

func cleanIndexxxTitle(title string) string {
	title = strings.TrimSpace(title)
	return strings.TrimSpace(indexxxTitleSuffix.ReplaceAllString(title, ""))
}

func indexxxPageLines(doc *goquery.Document) []string {
	src, _ := doc.Find("body").Html()
	src = regexp.MustCompile(`(?i)<br\s*/?>`).ReplaceAllString(src, "\n")
	src = regexp.MustCompile(`(?i)</(?:p|li|tr|div|h[1-6]|dt|dd|section|article|ul|table|dl)>`).ReplaceAllString(src, "\n")
	src = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(src, " ")
	src = html.UnescapeString(src)

	var out []string
	for _, line := range strings.Split(src, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func ParseIndexxxModelDocument(doc *goquery.Document, pageURL string) *IndexxxModel {
	model := &IndexxxModel{SourceURL: pageURL}
	model.Name = cleanIndexxxTitle(firstIndexxxValue(
		doc.Find("meta[property='og:title']").AttrOr("content", ""),
		doc.Find("h1").First().Text(),
	))
	if u, err := url.Parse(pageURL); err == nil {
		if m := indexxxModelURLPattern.FindStringSubmatch(u.Path); len(m) > 1 {
			model.Slug = strings.ToLower(m[1])
		}
	}

	model.Links = indexxxExternalLinks(doc)
	model.Sites = indexxxSiteRefs(indexxxPageLines(doc))
	model.Aliases = indexxxAliases(doc, indexxxPageLines(doc))
	return model
}

func firstIndexxxValue(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func indexxxAliases(doc *goquery.Document, lines []string) []string {
	text := strings.TrimSpace(doc.Find("[class*='alias']").First().Text())
	if text == "" {
		for _, line := range lines {
			lower := strings.ToLower(line)
			if strings.HasPrefix(lower, "aliases") || strings.HasPrefix(lower, "alias:") ||
				strings.HasPrefix(lower, "aka") || strings.HasPrefix(lower, "also known as") {
				text = line
				break
			}
		}
	}
	if colon := strings.Index(text, ":"); colon >= 0 && colon < 20 {
		text = strings.TrimSpace(text[colon+1:])
	}

	var out []string
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part != "" && len(part) <= 60 {
			out = append(out, part)
		}
	}
	return out
}

func indexxxHandleFromURL(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	last := ""
	if len(parts) > 0 {
		last = parts[len(parts)-1]
	}
	switch {
	case strings.HasSuffix(host, "instagram.com"):
		if len(parts) > 0 && parts[0] != "p" && parts[0] != "reel" {
			return parts[0]
		}
	case strings.HasSuffix(host, "modelmayhem.com"):
		for _, part := range parts {
			if indexxxNumericID.MatchString(part) {
				return part
			}
		}
	case strings.HasSuffix(host, "metart.com"), strings.HasSuffix(host, "metartnetwork.com"):
		for i, part := range parts {
			if strings.EqualFold(part, "model") && i+1 < len(parts) {
				return strings.TrimSuffix(parts[i+1], ".html")
			}
		}
	case strings.HasSuffix(host, "playboyplus.com"):
		return last
	}
	return last
}

func indexxxExternalLinks(doc *goquery.Document) []IndexxxLink {
	seen := map[string]bool{}
	var out []IndexxxLink
	doc.Find("a[href]").Each(func(_ int, selection *goquery.Selection) {
		href, ok := selection.Attr("href")
		if !ok {
			return
		}
		href = strings.TrimSpace(href)
		lower := strings.ToLower(href)
		if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(lower, "mailto:") ||
			strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "tel:") {
			return
		}
		u, err := url.Parse(href)
		if err != nil || u.Host == "" || !strings.EqualFold(u.Scheme, "https") {
			return
		}
		host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
		if host == "indexxx.com" || host == "www.indexxx.com" {
			raw := u.Query().Get("url")
			if raw == "" {
				return
			}
			u, err = url.Parse(raw)
			if err != nil || u.Host == "" || !strings.EqualFold(u.Scheme, "https") {
				return
			}
			host = strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
			if host == "indexxx.com" || host == "www.indexxx.com" {
				return
			}
		}
		link := IndexxxLink{Site: host, URL: u.String(), Handle: indexxxHandleFromURL(u)}
		if !seen[link.URL] {
			seen[link.URL] = true
			out = append(out, link)
		}
	})
	return out
}

func indexxxSiteRefs(lines []string) []IndexxxSiteRef {
	seen := map[string]*IndexxxSiteRef{}
	order := []string{}
	for _, line := range lines {
		match := indexxxSiteCount.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		name := strings.Trim(indexxxDatePrefix.ReplaceAllString(strings.TrimSpace(match[1]), ""), " -–—(|:")
		host := indexxxHostForProviderName(name)
		if host == "" {
			continue
		}
		count, err := strconv.Atoi(match[2])
		if err != nil || count <= 0 || count > 10000 {
			continue
		}
		key := strings.ToLower(host)
		ref, exists := seen[key]
		if !exists {
			ref = &IndexxxSiteRef{Site: name, Host: host}
			seen[key] = ref
			order = append(order, key)
		}
		if count > ref.SetCount {
			ref.SetCount = count
		}
		for _, detail := range strings.Split(match[3], ",") {
			detail = strings.Trim(detail, " ()[]")
			if detail != "" {
				ref.Details = append(ref.Details, detail)
			}
		}
	}
	out := make([]IndexxxSiteRef, 0, len(order))
	for _, key := range order {
		out = append(out, *seen[key])
	}
	return out
}

func indexxxHostForProviderName(name string) string {
	key := strings.Join(strings.Fields(strings.ToLower(name)), " ")
	hosts := map[string]string{
		"metart": "metart.com", "metart network": "metartnetwork.com",
		"metartx": "metartx.com", "metart x": "metartx.com",
		"playboy plus": "playboyplus.com", "playboy": "playboy.com",
		"femjoy": "femjoy.com", "sexart": "sexart.com",
		"the life erotic": "thelifeerotic.com", "eternal desire": "eternaldesire.com",
		"mpl studios": "mplstudios.com", "viv thomas": "vivthomas.com",
		"wow girls": "wowgirls.com", "rylsky art": "rylskyart.com",
		"zishy": "zishy.com", "euronudes": "euronudes1.com",
		"watch4beauty": "watch4beauty.com", "alsscan": "alsscan.com",
	}
	return hosts[key]
}

func DiscoverIndexxxAliases(query string) ([]IndexxxAliasCandidate, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("Indexxx query is empty")
	}

	targetURL := query
	if !IsIndexxxURL(targetURL) {
		slug := normalizeIndexxxSlug(query)
		if slug == "" {
			return nil, fmt.Errorf("invalid Indexxx model name")
		}
		targetURL = indexxxBaseURL + "/m/" + slug
	}

	doc, err := fetchIndexxxDocument(targetURL)
	if err != nil {
		return nil, err
	}
	model := ParseIndexxxModelDocument(doc, targetURL)
	if strings.TrimSpace(model.Name) == "" {
		return nil, fmt.Errorf("Indexxx model page did not contain supported metadata")
	}

	seen := map[string]bool{}
	candidates := []IndexxxAliasCandidate{}
	add := func(domain, alias string) {
		domain = strings.ToLower(strings.TrimPrefix(domain, "www."))
		provider, supported := indexxxProviderDomains[domain]
		if !supported {
			return
		}
		alias = strings.TrimSpace(alias)
		if alias == "" {
			return
		}
		key := provider + "\x00" + strings.ToLower(alias)
		if seen[key] {
			return
		}
		seen[key] = true
		candidates = append(candidates, IndexxxAliasCandidate{Domain: domain, Provider: provider, Alias: alias})
	}

	for _, ref := range model.Sites {
		add(ref.Host, model.Name)
	}
	for _, link := range model.Links {
		add(link.Site, link.Handle)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Provider == candidates[j].Provider {
			return candidates[i].Alias < candidates[j].Alias
		}
		return candidates[i].Provider < candidates[j].Provider
	})
	if len(candidates) == 0 {
		return nil, fmt.Errorf("Indexxx page did not contain any supported provider aliases")
	}
	return candidates, nil
}
