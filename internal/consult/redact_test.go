package consult

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

func TestMaskCredentialFormats(t *testing.T) {
	short := strings.Repeat("A", 20)
	long := strings.Repeat("Q", 40)
	for _, tc := range []struct{ kind, token string }{
		{"aws-key", "AKIA" + short[:16]}, {"aws-key", "ASIA" + short[:16]},
		{"github-token", "github_pat_" + short + "_99"},
		{"github-token", "ghs_" + "123_a-b.c_d.e-f"},
		{"anthropic-key", "sk-ant-" + short + "_-"},
		{"openai-key", "sk-proj-" + short}, {"openai-key", "sk-service-" + short},
		{"openai-key", "sk-svcacct-" + short}, {"openai-key", "sk-admin-" + short},
		{"openai-key", "sk-" + long + "12345678"},
	} {
		t.Run(tc.token[:4], func(t *testing.T) {
			checkMask(t, "("+tc.token+".", "([REDACTED:"+tc.kind+"].", maskCounts{tc.kind: 1})
		})
	}
	for _, prefix := range []string{"ghp_", "gho_", "ghu_", "ghs_", "ghr_"} {
		checkMask(t, prefix+long, "[REDACTED:github-token]", maskCounts{"github-token": 1})
	}
	for _, pair := range []struct{ prefix, suffix string }{
		{`aws_secret_access_key = "`, `"`}, {`"SecretAccessKey": "`, `"`}, {"SECRETACCESSKEY=", ""},
		{"TF_VAR_aws_secret_access_key=", ""}, {"awsSecretAccessKey: ", ""},
		{"TF_VAR_AKIA" + short[:16] + "_aws_secret_access_key=", ""},
	} {
		checkMask(t, pair.prefix+long+pair.suffix, pair.prefix+"[REDACTED:aws-secret]"+pair.suffix, maskCounts{"aws-secret": 1})
	}
	for _, text := range []string{"disk-encryption-configuration-key", "sk-slovakia-travel-itinerary",
		"ZAKIA" + short[:16], "AKIA" + short, "AKIA" + short[:16] + "suffix", "task_sk-" + long,
		"aws_secret_access_key=${" + long + "}", `SecretAccessKey: "` + long + `-x"`,
		"SecretAccessKey=" + long + "=", "a -----BEGIN PRIVATE KEY-----\nexample"} {
		checkMask(t, text, text, nil)
	}
}

func checkMask(t *testing.T, original, want string, counts maskCounts) {
	t.Helper()
	input := []byte(original)
	got, actual := maskSecrets(input)
	if string(got) != want || !maps.Equal(actual, counts) {
		t.Fatalf("maskSecrets(%q) = %q, %v; want %q, %v", original, got, actual, want, counts)
	}
	if len(got) > 0 {
		got[0] ^= 1
	}
	if !bytes.Equal(input, []byte(original)) {
		t.Fatal("masking modified or aliased the input")
	}
}

func TestMaskPrivateKeyLines(t *testing.T) {
	token := "ghp_" + strings.Repeat("A", 36)
	for _, br := range []string{"\n", "\r\n", `\n`, `\r\n`} {
		for _, indent := range []string{"", "  "} {
			start, end := "", "tail"
			if br[0] == '\\' {
				start, end = `{"private_key":"`, `"}`
			} else if indent != "" {
				start = "private_key: |" + br
			}
			begin := start + indent + "-----BEGIN PRIVATE KEY-----" + br
			finish := indent + "-----END PRIVATE KEY-----" + end
			// The last body's indentation belongs to the END marker's line.
			want := begin + "[REDACTED:private-key]" + br + br + br + finish
			checkMask(t, begin+indent+token+br+indent+"abc"+br+indent+"def"+br+finish, want, maskCounts{"private-key": 1})
			if br[0] == '\\' && !json.Valid([]byte(want)) {
				t.Fatal("invalid JSON")
			}
		}
	}
	begin := "-----BEGIN RSA PRIVATE KEY-----\n"
	end := "-----END RSA PRIVATE KEY-----" + token
	checkMask(t, begin+"body\n"+end, begin+"[REDACTED:private-key]\n"+end, maskCounts{"private-key": 1})
	for _, rest := range []string{"end", "-----END EC PRIVATE KEY-----"} {
		checkMask(t, begin+"\nabc\n"+rest, begin+"\n[REDACTED:private-key]\n", maskCounts{"private-key": 1})
	}
}

func TestMaskCountsAcrossFormats(t *testing.T) {
	long := strings.Repeat("Z", 40)
	input := strings.Join([]string{
		"ASIA" + long[:16], "SecretAccessKey=" + long, "gho_" + long, "sk-ant-" + long,
		"sk-admin-" + long, "-----BEGIN PRIVATE KEY-----", "body", "-----END PRIVATE KEY-----",
	}, "\n")
	want := strings.Join([]string{
		"[REDACTED:aws-key]", "SecretAccessKey=[REDACTED:aws-secret]", "[REDACTED:github-token]",
		"[REDACTED:anthropic-key]", "[REDACTED:openai-key]", "-----BEGIN PRIVATE KEY-----",
		"[REDACTED:private-key]", "-----END PRIVATE KEY-----",
	}, "\n")
	checkMask(t, input, want, maskCounts{"aws-key": 1, "aws-secret": 1, "github-token": 1,
		"anthropic-key": 1, "openai-key": 1, "private-key": 1})
}
