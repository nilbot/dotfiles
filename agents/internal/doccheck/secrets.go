package doccheck

import (
	"bytes"
	"errors"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
)

// allowSecret marks a line that the secret and proxy rules skip.
const allowSecret = "doccheck:allow-secret"

// secretPatterns are the secret rule's patterns, each with the name its
// findings give instead of the matched text.
var secretPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"credentialed URL", regexp.MustCompile(`https?:(//|\\/\\/)[^\s/?#@"']+@`)},
	{"sk- API key", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{32,}`)},
	{"GitHub token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}`)},
	{"GitHub fine-grained token", regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{22,}`)},
	{"npm auth token", regexp.MustCompile(`_auth(Token)?\s*=\s*\S+`)},
	{"JWT", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)},
	{"age identity", regexp.MustCompile(`AGE-SECRET-KEY-1[0-9A-Z]{58}`)},
	{"AWS access key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"PEM private key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"JFrog reference token", regexp.MustCompile(`cmVmdGtuOjAx[A-Za-z0-9+/=]{20,}`)},
	{"Artifactory API key", regexp.MustCompile(`\bAKCp[A-Za-z0-9]{60,}`)},
	{"Authorization header", regexp.MustCompile(`(?i)\bAuthorization:\s*(Bearer|Basic)\s+[A-Za-z0-9._~+/-]{16,}`)},
	{"credential variable", regexp.MustCompile(`\b[A-Z][A-Z0-9_]*(PASSWORD|TOKEN|SECRET|API_KEY)\s*=\s*[^\s$<{'"]{8,}`)},
}

// proxyPattern matches a proxy or package-index setting. Group 1 is the
// variable and the last group its value.
var proxyPattern = regexp.MustCompile(`(?i)\b(GOPROXY|GONOSUMDB|GONOPROXY|GOPRIVATE|GOINSECURE|GOSUMDB|HTTPS?_PROXY|ALL_PROXY|NO_PROXY|PIP_(EXTRA_)?INDEX_URL|PIP_TRUSTED_HOST|UV_(EXTRA_|DEFAULT_)?INDEX(_URL)?|UV_INDEX_[A-Z0-9_]+_(USERNAME|PASSWORD)|NPM_CONFIG_REGISTRY)["']?\s*[?+]?[=:]\s*["'` + "`" + `]?([^\s"'` + "`" + `]+)`)

// proxyFormPatterns match package-index or proxy settings in config or CLI
// syntax: pip index-url/extra-index-url/trusted-host, npm registry, and git
// http.proxy/https.proxy.
var proxyFormPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b((extra-)?index-url|registry|https?\.proxy)["']?(\s*=\s*|\s+)["']?([a-z][a-z0-9+.-]*://[^\s"']+)`),
	regexp.MustCompile(`(?i)\b(trusted-host)["']?(\s*=\s*|\s+)["']?([^\s"'=]+)`),
}

// publicProxyValues are the only values the proxy rule allows.
var publicProxyValues = []string{"https://proxy.golang.org,direct", "https://proxy.golang.org", "direct", "sum.golang.org"}

// checkSecrets applies the secret-file rule to every non-excluded listed path,
// and the secret and proxy rules to every text file (a listed regular file with
// no NUL byte in its first 8 KiB).
func checkSecrets(c *corpus) []Finding {
	var out []Finding
	for _, p := range c.activeFiles {
		switch path.Base(p) {
		case ".netrc", ".npmrc", "go.env":
			out = append(out, Finding{p, 0, "secret-file", "credential files are never committed"})
		}
		data, ok := c.content[p]
		if ok && bytes.IndexByte(data[:min(len(data), 8<<10)], 0) < 0 {
			out = append(out, scanText(p, data)...)
		}
	}
	return out
}

// ScanText applies the secret and proxy rules to r, giving name as every
// finding's Path. It reads r as text even when it holds a NUL byte, and fails
// when r is empty or unreadable.
func ScanText(name string, r io.Reader) ([]Finding, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("empty input: there is nothing to scan")
	}
	return scanText(name, data), nil
}

// flagged reports whether the secret or proxy rules flag text, which a
// finding must then withhold.
func flagged(text string) bool {
	return len(scanText("", []byte(text))) > 0
}

func scanText(name string, data []byte) []Finding {
	var out []Finding
	for i, line := range splitLines(data) {
		if strings.Contains(line, allowSecret) {
			continue
		}
		for _, s := range secretPatterns {
			if s.re.MatchString(line) {
				out = append(out, Finding{name, i + 1, "secret", "matches the " + s.name + " pattern"})
				break
			}
		}
		if f, ok := proxyFinding(line); ok {
			out = append(out, Finding{name, i + 1, "proxy", f})
		}
	}
	return out
}

func proxyFinding(line string) (string, bool) {
	for _, re := range slices.Concat([]*regexp.Regexp{proxyPattern}, proxyFormPatterns) {
		for _, m := range re.FindAllStringSubmatch(line, -1) {
			if !slices.Contains(publicProxyValues, strings.TrimRight(m[len(m)-1], ").,;:")) {
				return m[1] + " is set to a value other than the public ones", true
			}
		}
	}
	return "", false
}
