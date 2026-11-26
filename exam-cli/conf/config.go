package conf

import (
	"os"
	"strings"
)

type Config struct {
	APIBaseURL string
	Token      string
}

var conf *Config

func Pick() *Config { return conf }

func init() {
	conf = &Config{
		APIBaseURL: firstNonEmpty(os.Getenv("EXAM_API_URL"), readTrimmed("/etc/exam/api_url")),
		Token:      firstNonEmpty(os.Getenv("EXAM_TOKEN"), readTrimmed("/etc/exam/token")),
	}
	if conf.APIBaseURL == "" {
		conf.APIBaseURL = "http://host.docker.internal:8888"
	}
	conf.APIBaseURL = strings.TrimRight(conf.APIBaseURL, "/")
}

func readTrimmed(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
