package doccheck

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

var (
	// inlineLink matches an inline link or image, [text](target), and
	// captures its target.
	inlineLink = regexp.MustCompile(`\[[^\]]*\]\(([^)]*)\)`)
	uriScheme  = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// checkLinks applies the link rule to the inline links outside fenced code
// blocks and inline code spans of every non-excluded Markdown file, except
// those under docs/human-wishes/ and records under docs/decisions/archived/.
func checkLinks(c *corpus) []Finding {
	var out []Finding
	for _, p := range c.activeFiles {
		data, ok := c.content[p]
		if !ok || !strings.HasSuffix(p, ".md") || strings.HasPrefix(p, "docs/human-wishes/") ||
			(isRecord(p) && strings.HasPrefix(p, "docs/decisions/archived/")) {
			continue
		}
		for i, line := range prose(data) {
			for n, m := range inlineLink.FindAllStringSubmatch(stripCode(line), -1) {
				target := m[1]
				if uriScheme.MatchString(target) || strings.HasPrefix(target, "/") || strings.HasPrefix(target, "#") {
					continue
				}
				if cut := strings.IndexAny(target, "#?"); cut >= 0 {
					target = target[:cut]
				}
				if target == "" {
					out = append(out, Finding{p, i + 1, "link", fmt.Sprintf("link %d on this line has an empty target", n+1)})
					continue
				}
				decoded, err := url.PathUnescape(target)
				if err != nil {
					out = append(out, Finding{p, i + 1, "link", fmt.Sprintf("link %d on this line isn't valid percent-encoding", n+1)})
					continue
				}
				if resolved := path.Join(path.Dir(p), decoded); !c.listed[resolved] && !c.dirs[resolved] {
					out = append(out, Finding{p, i + 1, "link", fmt.Sprintf("link %d on this line doesn't resolve to a listed path", n+1)})
				}
			}
		}
	}
	return out
}
