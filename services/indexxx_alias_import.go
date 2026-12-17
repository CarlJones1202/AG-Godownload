package services

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type IndexxxAliasCandidate struct {
	Domain   string `json:"domain"`
	Provider string `json:"provider"`
	Alias    string `json:"alias"`
}

var indexxxProviderDomains = map[string]string{
	"metart.com":        "metart",
	"metartx.com":       "metartx",
	"playboyplus.com":   "playboyplus",
	"sexart.com":        "sexart",
	"thelifeerotic.com": "lifeerotic",
	"eternaldesire.com": "eternaldesire",
	"mplstudios.com":    "mplstudios",
	"vivthomas.com":     "vivthomas",
	"wowgirls.com":      "wowgirls",
	"rylskyart.com":     "rylskyart",
	"zishy.com":         "zishy",
	"euronudes1.com":    "euronudes",
	"watch4beauty.com":  "watch4beauty",
	"alsscan.com":       "alsscan",
	"femjoy.com":        "femjoy",
}

// ParseIndexxxAliasRows parses copied Indexxx website/model rows. Supported
// rows include tab-separated text, "domain | alias", and compact copied text
// such as "metart.comiDanna Bliss 18".
func ParseIndexxxAliasRows(raw string) ([]IndexxxAliasCandidate, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("paste the website and model-name rows from the Indexxx profile")
	}

	domains := make([]string, 0, len(indexxxProviderDomains))
	for domain := range indexxxProviderDomains {
		domains = append(domains, domain)
	}
	sort.Slice(domains, func(i, j int) bool {
		return len(domains[i]) > len(domains[j])
	})

	candidates := make([]IndexxxAliasCandidate, 0)
	seen := make(map[string]bool)
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		for _, domain := range domains {
			index := findIndexxxDomain(line, domain)
			if index < 0 {
				continue
			}

			alias := aliasAfterIndexxxDomain(line[index+len(domain):])
			if alias == "" {
				break
			}

			provider := indexxxProviderDomains[domain]
			key := provider + "\x00" + strings.ToLower(alias)
			if !seen[key] {
				seen[key] = true
				candidates = append(candidates, IndexxxAliasCandidate{
					Domain:   domain,
					Provider: provider,
					Alias:    alias,
				})
			}
			break
		}
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("no supported studio rows found; paste rows as domain, then the model name (for example: metart.com | Danna Bliss)")
	}
	return candidates, nil
}

func findIndexxxDomain(line, domain string) int {
	lowerLine := strings.ToLower(line)
	for offset := 0; offset < len(lowerLine); {
		index := strings.Index(lowerLine[offset:], domain)
		if index < 0 {
			return -1
		}
		index += offset
		end := index + len(domain)
		validEnd := end == len(line) || !isDomainRune(rune(line[end]))
		if !validEnd && end+1 < len(line) && line[end] == 'i' && isUppercase(rune(line[end+1])) {
			validEnd = true
		}
		validStart := index == 0 || !isDomainRune(rune(line[index-1])) || line[index-1] == '.'
		if validStart && validEnd {
			return index
		}
		offset = end
	}
	return -1
}

func isDomainRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') || r == '-' || r == '.'
}

func aliasAfterIndexxxDomain(suffix string) string {
	suffix = strings.TrimSpace(suffix)
	if strings.HasPrefix(suffix, "/") || strings.HasPrefix(suffix, "?") || strings.HasPrefix(suffix, "#") {
		tab := strings.IndexByte(suffix, '\t')
		if tab < 0 {
			return ""
		}
		suffix = suffix[tab+1:]
	}
	suffix = strings.TrimLeft(suffix, "\t |:—–-•·")
	if suffix == "" {
		return ""
	}

	// The Indexxx website row can place its info icon directly after the host.
	runes := []rune(suffix)
	if len(runes) > 1 && runes[0] == 'i' && isUppercase(runes[1]) {
		suffix = string(runes[1:])
	}

	fields := strings.Fields(suffix)
	if len(fields) > 0 && strings.EqualFold(fields[0], "i") {
		fields = fields[1:]
	}

	// The copied row can include a gallery count and tags after the model name.
	for i := 1; i < len(fields); i++ {
		count := strings.Trim(fields[i], ",.;")
		if _, err := strconv.Atoi(count); err == nil {
			fields = fields[:i]
			break
		}
		if strings.EqualFold(strings.Trim(fields[i], ",.;"), "vid") {
			fields = fields[:i]
			break
		}
	}
	alias := strings.TrimSpace(strings.Join(fields, " "))
	alias = strings.Trim(alias, "|:—–-•·")
	return alias
}

func isUppercase(r rune) bool {
	return r >= 'A' && r <= 'Z'
}
