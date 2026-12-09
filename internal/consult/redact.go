package consult

import (
	"bytes"
	"regexp"
	"strings"
)

const pemBreak = `(?:\r\n|\n|\\r\\n|\\n)`

var (
	pemBegin    = regexp.MustCompile(`-----BEGIN ((?:[A-Za-z0-9-]+ )*PRIVATE KEY)-----` + pemBreak)
	lineBreak   = regexp.MustCompile(pemBreak)
	credentials = regexp.MustCompile(strings.Join([]string{
		`(?P<aws>AKIA[A-Z0-9]{16}|ASIA[A-Z0-9]{16})`,
		`(?i:aws_secret_access_key|SecretAccessKey)["']?[ \t]*[=:][ \t]*(?P<quote>["']?)(?P<secret>[A-Za-z0-9/+]{40})`,
		`(?P<github>ghs_[0-9]+_[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+|gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{22,})`,
		`(?P<anthropic>sk-ant-[A-Za-z0-9_-]{20,})`,
		`(?P<openai>sk-(?:proj-|svcacct-|admin-|service-)[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9]{40,})`,
	}, "|"))
)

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

func maskCredentials(out *bytes.Buffer, counts maskCounts, data []byte, start int) {
	for search := start; search < len(data); {
		m := credentials.FindSubmatchIndex(data[search:])
		if m == nil {
			break
		}
		begin, end := search+m[0], search+m[1]
		// FindSubmatchIndex stores start/end offsets for each named group.
		group := func(name string) int { return 2 * credentials.SubexpIndex(name) }
		offset := search
		search = begin + 1
		// The aws-secret name is specific enough to match inside a longer
		// identifier, such as TF_VAR_aws_secret_access_key. A rejected match
		// resumes one byte on, so an aws-secret name later in the same
		// identifier is still found; other kinds there fail this check again.
		if m[group("secret")] < 0 && begin > 0 && identifierByte(data[begin-1]) {
			continue
		}
		kind := ""
		switch {
		case m[group("aws")] >= 0:
			if end < len(data) && identifierByte(data[end]) {
				continue
			}
			kind = "aws-key"
		case m[group("secret")] >= 0:
			quote := group("quote")
			if m[quote] < m[quote+1] {
				if end == len(data) || data[end] != data[offset+m[quote]] {
					continue
				}
			} else if end < len(data) && (identifierByte(data[end]) || strings.IndexByte("/+=", data[end]) >= 0) {
				continue
			}
			kind, begin = "aws-secret", offset+m[group("secret")]
		case m[group("github")] >= 0:
			kind = "github-token"
		case m[group("anthropic")] >= 0:
			kind = "anthropic-key"
		default:
			kind = "openai-key"
		}
		out.Write(data[start:begin])
		out.WriteString("[REDACTED:" + kind + "]")
		counts[kind]++
		start, search = end, end
	}
	out.Write(data[start:])
}
