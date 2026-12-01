package classify

import "strings"

type Class string

const (
	Human     Class = "human"
	Automatic Class = "automatic"
	Unknown   Class = "unknown"
)

type Input struct {
	UserAgent        string
	SecondsSinceSend int
}

type Result struct {
	Class      Class
	Confidence int
}

var automatedMarkers = []string{
	"bot",
	"crawler",
	"spider",
	"preview",
	"scanner",
	"headlesschrome",
	"phantomjs",
	"python-requests",
	"go-http-client",
	"curl/",
	"wget/",
	"java/",
	"okhttp",
	"libwww",
	"proofpoint",
	"barracuda",
	"mimecast",
	"symantec",
	"forcepoint",
	"trendmicro",
	"mcafee",
	"sophos",
	"messagelabs",
	"fireeye",
	"safelinks",
	"urlscan",
}

const (
	instantOpenSeconds = 3
	quickOpenSeconds   = 10
	settledOpenSeconds = 30
)

func Open(in Input) Result {
	ua := strings.ToLower(strings.TrimSpace(in.UserAgent))
	seconds := in.SecondsSinceSend
	if seconds < 0 {
		seconds = 0
	}

	if ua == "" {
		return Result{Automatic, 90}
	}
	for _, marker := range automatedMarkers {
		if strings.Contains(ua, marker) {
			return Result{Automatic, 95}
		}
	}
	if seconds < instantOpenSeconds {
		return Result{Automatic, 85}
	}

	if strings.Contains(ua, "googleimageproxy") {
		if seconds >= quickOpenSeconds {
			return Result{Human, 85}
		}
		return Result{Human, 60}
	}

	switch {
	case seconds < quickOpenSeconds:
		return Result{Unknown, 50}
	case seconds < settledOpenSeconds:
		return Result{Human, 60}
	default:
		return Result{Human, 75}
	}
}
