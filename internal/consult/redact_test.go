package consult

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"
	"testing"
	"time"
)

func TestMaskCredentialFormats(t *testing.T) {
	t.Parallel()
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
	for _, cc := range []string{"cc", "Cc", "cC", "CC"} {
		prefix := "ſecretA" + cc + "eſſKey="
		checkMask(t, prefix+long, prefix+"[REDACTED:aws-secret]", maskCounts{"aws-secret": 1})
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
	// maps.Equal treats a nil map as empty; the masker always returns a map.
	if string(got) != want || actual == nil || !maps.Equal(actual, counts) {
		t.Fatalf("maskSecrets(%q) = %q, %v; want %q, %v", original, got, actual, want, counts)
	}
	if len(got) > 0 {
		got[0] ^= 1
	}
	if !bytes.Equal(input, []byte(original)) {
		t.Fatal("masking modified or aliased the input")
	}
}

// The former fuzz seeds, with the output recorded from the masker in v0.29.4.
func TestMaskEdgeCases(t *testing.T) {
	t.Parallel()
	value := strings.Repeat("Q", 40)
	key := "ghp_" + value
	aws := "AKIA" + value[:16]
	google := "AIza" + value[:35]
	redact := func(kind string) string { return "[REDACTED:" + kind + "]" }
	for _, tc := range []struct {
		in, out string
		counts  maskCounts
	}{
		{"", "", nil},
		{"plain text: a = b", "plain text: a = b", nil},
		{"\x00\xff\xc2" + key + "\xfe\x00", "\x00\xff\xc2" + redact("github-token") + "\xfe\x00", maskCounts{"github-token": 1}},
		// ſ is the long s and K the Kelvin sign; both fold to ASCII letters.
		{"TF_VAR_awſ_seCret_aCcEss_KEy='" + value + "'", "TF_VAR_awſ_seCret_aCcEss_KEy='" + redact("aws-secret") + "'",
			maskCounts{"aws-secret": 1}},
		{"ſecretACCeſſKey=" + value, "ſecretACCeſſKey=" + redact("aws-secret"), maskCounts{"aws-secret": 1}},
		{"SecretAcCesSKey=" + value, "SecretAcCesSKey=" + redact("aws-secret"), maskCounts{"aws-secret": 1}},
		{"Secreta ccessKey=" + value, "Secreta ccessKey=" + value, nil},
		{"sk-ant-aws_secret_access_key=" + value, redact("anthropic-key") + "=" + redact("aws-secret"),
			maskCounts{"anthropic-key": 1, "aws-secret": 1}},
		{"SecretAccessKey='" + value + "'" + key, "SecretAccessKey='" + redact("aws-secret") + "'" + redact("github-token"),
			maskCounts{"aws-secret": 1, "github-token": 1}},
		{"SecretAccessKey=\"" + value + "'", "SecretAccessKey=\"" + value + "'", nil},
		{aws + "x." + key, aws + "x." + redact("github-token"), maskCounts{"github-token": 1}},
		{google + "_." + aws, google + "_." + redact("aws-key"), maskCounts{"aws-key": 1}},
		{aws + "," + google, redact("aws-key") + "," + redact("google-api-key"), maskCounts{"aws-key": 1, "google-api-key": 1}},
		{"-----BEGIN PRIVATE KEY-----\nbody\n-----END PRIVATE KEY-----" + key,
			"-----BEGIN PRIVATE KEY-----\n" + redact("private-key") + "\n-----END PRIVATE KEY-----" + key, maskCounts{"private-key": 1}},
		{"-----BEGIN RSA PRIVATE KEY-----\\r\\n" + key + "\\n-----END EC PRIVATE KEY-----",
			"-----BEGIN RSA PRIVATE KEY-----\\r\\n" + redact("private-key") + "\\n", maskCounts{"private-key": 1}},
		{"sk_live_" + value + " / xoxb-" + value + " / github_pat_" + value,
			redact("stripe-key") + " / " + redact("slack-token") + " / " + redact("github-token"),
			maskCounts{"stripe-key": 1, "slack-token": 1, "github-token": 1}},
	} {
		checkMask(t, tc.in, tc.out, tc.counts)
	}
	// An AWS key between two copies of one byte is masked unless that byte
	// can continue an identifier.
	const joins = "-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"
	for i := range 256 {
		b := string([]byte{byte(i)})
		if strings.Contains(joins, b) {
			checkMask(t, b+aws+b, b+aws+b, nil)
		} else {
			checkMask(t, b+aws+b, b+redact("aws-key")+b, maskCounts{"aws-key": 1})
		}
	}
}

// Source lines that hold credential-like words but no credential mask
// nothing, at the start, end or throughout 64 KiB; one long token masks once.
func TestMaskLongInputs(t *testing.T) {
	t.Parallel()
	line := "  endpoint_url := config.Get(\"api_url\"); // sk-test and ghp_short\n"
	source := strings.Repeat(line, (65536+len(line)-1)/len(line))[:65536]
	late := source[:len(source)-len(" // success")] + " // success"
	for _, text := range []string{source, late, strings.Repeat(" A g r s x", 64)} {
		checkMask(t, text, text, nil)
	}
	token := "sk-proj-" + strings.Repeat("q", 65536-len("sk-proj-"))
	checkMask(t, token, "[REDACTED:openai-key]", maskCounts{"openai-key": 1})
}

func TestMaskResultOwnership(t *testing.T) {
	t.Parallel()
	for _, input := range [][]byte{nil, {}, []byte("plain"), []byte(" ghp_" + strings.Repeat("A", 36))} {
		original := bytes.Clone(input)
		got, counts := maskSecrets(input)
		saved := bytes.Clone(got)
		counts["caller"] = 1
		other, separate := maskSecrets(input)
		if len(other) > 0 {
			other[0] ^= 1
		}
		if !bytes.Equal(saved, got) || !bytes.Equal(original, input) || separate["caller"] != 0 ||
			counts["caller"] != 1 || (len(input) == 0 && got != nil) {
			t.Fatal("masker returned shared or inconsistent results")
		}
	}
}

func TestMaskPrivateKeyLines(t *testing.T) {
	t.Parallel()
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
	footer := "-----END RSA PRIVATE KEY-----\nSecretAccessKey="
	checkMask(t, begin+strings.Repeat("body", 32)+"\n"+footer+strings.Repeat("Q", 40),
		begin+"[REDACTED:private-key]\n"+footer+"[REDACTED:aws-secret]", maskCounts{"private-key": 1, "aws-secret": 1})
	end := "-----END RSA PRIVATE KEY-----" + token
	checkMask(t, begin+"body\n"+end, begin+"[REDACTED:private-key]\n"+end, maskCounts{"private-key": 1})
	for _, rest := range []string{"end", "-----END EC PRIVATE KEY-----"} {
		checkMask(t, begin+"\nabc\n"+rest, begin+"\n[REDACTED:private-key]\n", maskCounts{"private-key": 1})
	}
}

func TestMaskCountsAcrossFormats(t *testing.T) {
	t.Parallel()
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

func TestMaskSlackGoogleAndStripeKeys(t *testing.T) {
	t.Parallel()
	letters := strings.Repeat("b", 40)
	google := func(fill string) string { return "AIza" + strings.Repeat(fill, 17) + "x" }
	for _, tc := range []struct{ kind, token string }{
		{"slack-token", "xoxb-" + letters[:24]}, {"slack-token", "xoxp-" + "12345678-12345678"[:17] + "9"},
		{"slack-token", "xoxa-" + letters[:8]}, {"slack-token", "xoxr-" + letters[:12]},
		{"slack-token", "xoxs-" + letters[:12]}, {"slack-token", "xapp-" + "1-" + letters[:24]},
		{"google-api-key", google("a_")}, {"stripe-key", "sk_live_" + letters[:24]},
		{"stripe-key", "rk_live_" + letters[:24]},
	} {
		t.Run(tc.token[:5], func(t *testing.T) {
			checkMask(t, "("+tc.token+")", "([REDACTED:"+tc.kind+"])", maskCounts{tc.kind: 1})
		})
	}
	checkMask(t, google("a_")+","+google("b-"), "[REDACTED:google-api-key],[REDACTED:google-api-key]",
		maskCounts{"google-api-key": 2})
	checkMask(t, "sk_live_"+letters[:30]+"_fixture", "[REDACTED:stripe-key]_fixture", maskCounts{"stripe-key": 1})
	// A token that swallows an aws-secret name leaves the value masked.
	value := strings.Repeat("Q", 40)
	checkMask(t, "sk_live_"+letters[:20]+"SecretAccessKey="+value, "[REDACTED:stripe-key]=[REDACTED:aws-secret]",
		maskCounts{"stripe-key": 1, "aws-secret": 1})
	checkMask(t, "sk-ant-"+"aws_secret_access_key="+value, "[REDACTED:anthropic-key]=[REDACTED:aws-secret]",
		maskCounts{"anthropic-key": 1, "aws-secret": 1})
	for _, text := range []string{"sk_test_" + letters[:24], "rk_test_" + letters[:24], "xoxb-" + letters[:5],
		"xapp-experimental-feature-flag", "AIza" + letters[:34], "AIza" + letters[:36], "prefix_sk_live_" + letters[:24]} {
		checkMask(t, text, text, nil)
	}
}

func TestMaskCountsAllNineKinds(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("Z", 40)
	slack := "xoxb-" + long[:24]
	input := strings.Join([]string{
		"ASIA" + long[:16], "SecretAccessKey=" + long, "gho_" + long, "sk-ant-" + long, "sk-admin-" + long,
		slack, "AIza" + long[:35], "sk_live_" + long[:24],
		"-----BEGIN PRIVATE KEY-----", slack, "-----END PRIVATE KEY-----",
	}, "\n")
	want := strings.Join([]string{
		"[REDACTED:aws-key]", "SecretAccessKey=[REDACTED:aws-secret]", "[REDACTED:github-token]",
		"[REDACTED:anthropic-key]", "[REDACTED:openai-key]", "[REDACTED:slack-token]", "[REDACTED:google-api-key]",
		"[REDACTED:stripe-key]", "-----BEGIN PRIVATE KEY-----", "[REDACTED:private-key]", "-----END PRIVATE KEY-----",
	}, "\n")
	checkMask(t, input, want, maskCounts{"aws-key": 1, "aws-secret": 1, "github-token": 1, "anthropic-key": 1,
		"openai-key": 1, "slack-token": 1, "google-api-key": 1, "stripe-key": 1, "private-key": 1})
}

//gavel:serial times masking against a 5s bound, which the load of parallel tests can pass
func TestMaskScanTimeGrowsWithInputSize(t *testing.T) {
	for _, prefix := range []string{
		"sk-proj-", "xoxb-", " sk-proj-short", " xoxb-short", " SecretAccessKey=short",
		" SecretAccessKey=" + strings.Repeat("Q", 41), " AKIA" + strings.Repeat("Q", 17),
		" AIza" + strings.Repeat("Q", 36),
	} {
		input := []byte("a" + strings.Repeat(prefix, (1<<20)/len(prefix)))
		started := time.Now()
		got, counts := maskSecrets(input)
		if took := time.Since(started); took > 5*time.Second {
			t.Errorf("masking 1 MiB of repeated %s took %s", prefix, took)
		}
		if !bytes.Equal(got, input) || len(counts) != 0 {
			t.Errorf("masking repeated %s changed the input or counted %v", prefix, counts)
		}
	}
}
