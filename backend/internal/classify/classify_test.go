package classify

import "testing"

const (
	gmailProxy  = "Mozilla/5.0 (Windows NT 5.1; rv:11.0) Gecko Firefox/11.0 (via ggpht.com GoogleImageProxy)"
	outlook     = "Microsoft Office/16.0 (Windows NT 10.0; Microsoft Outlook 16.0.14326; Pro)"
	iphoneMail  = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148"
	thunderbird = "Mozilla/5.0 (X11; Linux x86_64; rv:109.0) Gecko/20100101 Thunderbird/102.0"
	yahooProxy  = "YahooMailProxy; https://help.yahoo.com/kb/yahoo-mail-proxy-SLN28749.html"
	chrome      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36"
)

type labeled struct {
	name    string
	ua      string
	seconds int
	want    Class
}

var corpus = []labeled{
	{"gmail proxy after a minute", gmailProxy, 60, Human},
	{"gmail proxy after ten minutes", gmailProxy, 600, Human},
	{"gmail proxy after an hour", gmailProxy, 3600, Human},
	{"gmail proxy after twelve seconds", gmailProxy, 12, Human},
	{"gmail proxy after a day", gmailProxy, 86400, Human},
	{"outlook desktop after two minutes", outlook, 120, Human},
	{"outlook desktop after an hour", outlook, 3600, Human},
	{"iphone mail after five minutes", iphoneMail, 300, Human},
	{"iphone mail after a day", iphoneMail, 90000, Human},
	{"thunderbird after ninety seconds", thunderbird, 90, Human},
	{"yahoo proxy after three minutes", yahooProxy, 180, Human},
	{"chrome after seven minutes", chrome, 420, Human},
	{"chrome after forty seconds", chrome, 40, Human},
	{"outlook desktop after twenty seconds", outlook, 20, Human},
	{"gmail proxy after fifteen seconds", gmailProxy, 15, Human},
	{"thunderbird after four hours", thunderbird, 14400, Human},

	{"empty user agent after a day", "", 86400, Automatic},
	{"empty user agent instantly", "", 0, Automatic},
	{"whitespace user agent", "   ", 300, Automatic},
	{"bing preview", "Mozilla/5.0 (compatible; BingPreview/1.0b)", 400, Automatic},
	{"slack link expander", "Slackbot-LinkExpanding 1.0 (+https://api.slack.com/robots)", 30, Automatic},
	{"python requests", "python-requests/2.31.0", 500, Automatic},
	{"curl", "curl/8.4.0", 200, Automatic},
	{"go client", "Go-http-client/2.0", 700, Automatic},
	{"googlebot image", "Googlebot-Image/1.0", 60, Automatic},
	{"headless chrome", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 HeadlessChrome/119.0.0.0 Safari/537.36", 90, Automatic},
	{"proofpoint scanner", "Mozilla/5.0 (compatible; Proofpoint URL Defense)", 45, Automatic},
	{"mimecast scanner", "Mimecast Security Scanner", 20, Automatic},
	{"barracuda scanner", "Barracuda Sentinel", 300, Automatic},
	{"gmail proxy within a second", gmailProxy, 1, Automatic},
	{"gmail proxy at delivery", gmailProxy, 0, Automatic},
	{"chrome within two seconds", chrome, 2, Automatic},
	{"iphone mail instant", iphoneMail, 0, Automatic},
	{"outlook instant", outlook, 1, Automatic},
	{"safelinks style scanner", "Microsoft-SafeLinks/1.0", 8, Automatic},
	{"java client", "Java/17.0.8", 150, Automatic},
	{"okhttp client", "okhttp/4.12.0", 90, Automatic},
}

func TestClassifierAccuracyOnLabeledCorpus(t *testing.T) {
	correct, baselineCorrect, humans := 0, 0, 0
	for _, c := range corpus {
		got := Open(Input{UserAgent: c.ua, SecondsSinceSend: c.seconds})
		if got.Class == c.want {
			correct++
		} else {
			t.Errorf("%s: got %s (%d), want %s", c.name, got.Class, got.Confidence, c.want)
		}
		if c.want == Human {
			baselineCorrect++
			humans++
		}
	}
	total := len(corpus)
	accuracy := float64(correct) / float64(total)
	baseline := float64(baselineCorrect) / float64(total)
	automatic := total - humans
	t.Logf("corpus %d opens (%d human, %d automatic)", total, humans, automatic)
	t.Logf("count every hit as a read: %.1f%% correct, %d of %d automatic opens counted as reads", baseline*100, automatic, automatic)
	t.Logf("classifier: %.1f%% correct", accuracy*100)
	if accuracy < 0.95 {
		t.Fatalf("accuracy %.1f%% fell below 95%%", accuracy*100)
	}
}

func TestOpenRules(t *testing.T) {
	cases := []struct {
		name    string
		in      Input
		class   Class
		atLeast int
	}{
		{"negative seconds treated as instant", Input{chrome, -5}, Automatic, 80},
		{"scanner marker beats a late open", Input{"Mimecast Security Scanner", 9999}, Automatic, 90},
		{"gmail proxy settled", Input{gmailProxy, 600}, Human, 80},
		{"generic client quick open is unknown", Input{chrome, 5}, Unknown, 50},
		{"generic client settled open", Input{chrome, 600}, Human, 70},
	}
	for _, c := range cases {
		got := Open(c.in)
		if got.Class != c.class || got.Confidence < c.atLeast {
			t.Errorf("%s: got %s (%d), want %s with at least %d", c.name, got.Class, got.Confidence, c.class, c.atLeast)
		}
	}
}

func TestConfidenceStaysInRange(t *testing.T) {
	for _, ua := range []string{"", chrome, gmailProxy, "curl/8"} {
		for _, s := range []int{-1, 0, 2, 3, 9, 10, 29, 30, 100000} {
			r := Open(Input{ua, s})
			if r.Confidence < 0 || r.Confidence > 100 {
				t.Fatalf("confidence %d out of range for %q at %d", r.Confidence, ua, s)
			}
		}
	}
}
