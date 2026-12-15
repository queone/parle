package consult

import (
	"bytes"
	"regexp"
	"strings"
)

const pemBreak = `(?:\r\n|\n|\\r\\n|\\n)`

// tokenKinds maps each token pattern's group name to its kind. A token must
// start the text or follow a byte that is not an identifier byte.
var tokenKinds = []struct{ group, kind, pattern string }{
	{"aws", "aws-key", `(?:AKIA|ASIA)[A-Z0-9]{16}`},
	{"github", "github-token", `ghs_[0-9]+_[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+|gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{22,}`},
	{"anthropic", "anthropic-key", `sk-ant-[A-Za-z0-9_-]{20,}`},
	{"openai", "openai-key", `sk-(?:proj-|svcacct-|admin-|service-)[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9]{40,}`},
	{"slack", "slack-token", `xox[baprs]-[A-Za-z0-9-]{8,}|xapp-[0-9]-[A-Za-z0-9-]{20,}`},
	{"google", "google-api-key", `AIza[A-Za-z0-9_-]{35}`},
	{"stripe", "stripe-key", `[sr]k_live_[A-Za-z0-9]{20,}`},
}

var (
	pemBegin  = regexp.MustCompile(`-----BEGIN ((?:[A-Za-z0-9-]+ )*PRIVATE KEY)-----` + pemBreak)
	lineBreak = regexp.MustCompile(pemBreak)
	// awsSecret matches an aws-secret name, separator, and value. The name
	// is specific enough to match inside a longer identifier, such as
	// TF_VAR_aws_secret_access_key, so it needs no leading boundary.
	awsSecret = regexp.MustCompile(`(?P<name>(?i:aws_secret_access_key|SecretAccessKey))["']?[ \t]*[=:][ \t]*` +
		`(?P<quote>["']?)(?P<secret>[A-Za-z0-9/+]{40})`)
	// The caller checks the preceding byte and presents a possible token start.
	tokensAtStart = compileTokens()
)

func compileTokens() *regexp.Regexp {
	var groups []string
	for _, k := range tokenKinds {
		groups = append(groups, "(?P<"+k.group+">"+k.pattern+")")
	}
	all := strings.Join(groups, "|")
	return regexp.MustCompile(`\A(?:` + all + `)`)
}

func identifierByte(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_' || b == '-'
}

type maskCounts map[string]int

// maskSecrets writes a separate byte slice, copying unmatched bytes verbatim.
func maskSecrets(data []byte) ([]byte, maskCounts) {
	var out bytes.Buffer
	counts := maskCounts{}
	start := 0
	for search := 0; search < len(data); {
		m := pemBegin.FindSubmatchIndex(data[search:])
		if m == nil {
			break
		}
		begin, body := search+m[0], search+m[1]
		before := bytes.TrimRight(data[:begin], " \t")
		if len(before) != 0 && !bytes.ContainsAny(before[len(before)-1:], "\n\"'") && !bytes.HasSuffix(before, []byte(`\n`)) {
			search = begin + 1
			continue
		}
		maskCredentials(&out, counts, data[:begin], start)
		out.Write(data[begin:body])
		endMarker := []byte("-----END " + string(data[search+m[2]:search+m[3]]) + "-----")
		end := bytes.Index(data[body:], endMarker)
		next := len(data)
		if end < 0 {
			end = len(data) - body
		} else {
			next = body + end + len(endMarker)
		}
		bodyEnd := body + end
		if next > bodyEnd {
			for bodyEnd > body && (data[bodyEnd-1] == ' ' || data[bodyEnd-1] == '\t') {
				bodyEnd--
			}
		}
		maskKeyBody(&out, counts, data[body:bodyEnd])
		out.Write(data[bodyEnd:next])
		start, search = next, next
	}
	maskCredentials(&out, counts, data, start)
	return out.Bytes(), counts
}

func maskKeyBody(out *bytes.Buffer, counts maskCounts, body []byte) {
	wrote := false
	for len(body) > 0 {
		end, next := len(body), len(body)
		if br := lineBreak.FindIndex(body); br != nil {
			end, next = br[0], br[1]
		}
		if !wrote && end > 0 {
			out.WriteString("[REDACTED:private-key]")
			counts["private-key"]++
			wrote = true
		}
		out.Write(body[end:next])
		body = body[next:]
	}
}

// Both AWS assignment names contain "cc". The Unicode fold class for c
// contains only c and C. A name cannot start after their last adjacent pair.
func lastFoldedCC(data []byte) int {
	for i := len(data) - 1; i > 0; i-- {
		if (data[i] == 'c' || data[i] == 'C') && (data[i-1] == 'c' || data[i-1] == 'C') {
			return i - 1
		}
	}
	return -1
}

// maskCredentials masks the aws-secret values and the token kinds in
// data[start:] and writes the result to out. The end of data counts as the
// end of the text. It finds the values first and masks tokens only in the text
// between them, so a token that swallows a secret's name leaves the value
// masked.
func maskCredentials(out *bytes.Buffer, counts maskCounts, data []byte, start int) {
	last := start + lastFoldedCC(data[start:])
	name, quote, secret := 2*awsSecret.SubexpIndex("name"), 2*awsSecret.SubexpIndex("quote"), 2*awsSecret.SubexpIndex("secret")
	for search := start; search <= last; {
		m := awsSecret.FindSubmatchIndex(data[search:])
		if m == nil {
			break
		}
		begin, value, end := search+m[name], search+m[secret], search+m[1]
		search = begin + 1
		if m[quote] < m[quote+1] {
			// A quoted value must end at its closing quote.
			if end == len(data) || data[end] != data[value-1] {
				continue
			}
		} else if end < len(data) && (identifierByte(data[end]) || strings.IndexByte("/+=", data[end]) >= 0) {
			continue
		}
		// No token holds a separator or quote, so none runs on into the value.
		maskTokens(out, counts, data[:value], start)
		out.WriteString("[REDACTED:aws-secret]")
		counts["aws-secret"]++
		start, search = end, end
	}
	maskTokens(out, counts, data, start)
}

// maskTokens masks the token kinds in data[start:] and writes the result to
// out. The end of data counts as the end of the text.
func maskTokens(out *bytes.Buffer, counts maskCounts, data []byte, start int) {
	for begin := start; begin+1 < len(data); begin++ {
		// Only these initial bytes occur in tokenKinds. The preceding byte in
		// the original slice still sets the boundary after a PEM or AWS match.
		switch data[begin] {
		case 'A', 'g', 'r', 's', 'x':
		default:
			continue
		}
		// Every prefix also has a second identifier byte. Skip isolated initials.
		if !identifierByte(data[begin+1]) || (begin > 0 && identifierByte(data[begin-1])) {
			continue
		}
		m := tokensAtStart.FindSubmatchIndex(data[begin:])
		if m == nil {
			continue
		}
		var kind string
		for i, k := range tokenKinds {
			if m[2*(i+1)] >= 0 {
				kind = k.kind
				break
			}
		}
		end := begin + m[1]
		// The fixed-length kinds must not run on into a longer identifier.
		if (kind == "aws-key" || kind == "google-api-key") && end < len(data) && identifierByte(data[end]) {
			continue
		}
		out.Write(data[start:begin])
		out.WriteString("[REDACTED:" + kind + "]")
		counts[kind]++
		start, begin = end, end-1
	}
	out.Write(data[start:])
}
