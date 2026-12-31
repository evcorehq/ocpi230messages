//go:build !unit && !integration

package tokens_test

import (
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230messages/tokens"
	types "github.com/evcorehq/ocpi230types"
)

const (
	allExamples = -1
	urlGroup    = 1
	moduleName  = "/tokens"
)

// TestSpecURLs reads every example URL of the Sender Interface in the Tokens
// chapter and builds the same URL again.
func TestSpecURLs(t *testing.T) {
	t.Parallel()

	const (
		lists          = 4
		authorizations = 2
	)

	chapter, err := os.ReadFile("../testdata/spec/mod_tokens.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	_, sender, found := strings.Cut(
		string(chapter), "\n==== Sender Interface\n",
	)
	if !found {
		t.Fatal("the chapter has no Sender Interface")
	}

	examples := regexp.MustCompile("`\\+(https://.*)\\+`").
		FindAllStringSubmatch(sender, allExamples)

	counts := map[string]int{}

	for _, example := range examples {
		counts[checkURL(t, example[urlGroup])]++
	}

	if counts[http.MethodGet] != lists ||
		counts[http.MethodPost] != authorizations {
		t.Errorf("got %v", counts)
	}
}

// checkURL reads the example URL in text, builds it again, and returns its
// method.
func checkURL(t *testing.T, text string) string {
	t.Helper()

	want, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	endpoint, _, _ := strings.Cut(text, moduleName)
	_, path, _ := strings.Cut(want.EscapedPath(), moduleName)

	method := http.MethodGet
	if strings.HasSuffix(path, "/authorize") {
		method = http.MethodPost
	}

	got, err := tokens.ParseSender(method, path, want.Query(), nil)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	checkSameURL(t, got, endpoint+moduleName, want)

	return got.Method()
}

// checkSameURL checks that the request has the URL want. The parameters can be
// in another order, each date gets a "Z", and a "/" at the end of the path is
// not kept.
func checkSameURL(
	t *testing.T, got tokens.Request, endpoint string, want *url.URL,
) {
	t.Helper()

	address, err := types.NewURL(endpoint)
	if err != nil {
		t.Fatal(err)
	}

	text, err := got.URL(address)
	if err != nil {
		t.Fatal(err)
	}

	built, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	query := want.Query()
	for _, name := range []string{"date_from", "date_to"} {
		if query.Has(name) {
			query.Set(name, strings.TrimSuffix(query.Get(name), "Z")+"Z")
		}
	}

	expected := *want
	expected.Path = strings.TrimSuffix(want.Path, "/")
	expected.RawQuery = query.Encode()
	built.RawQuery = built.Query().Encode()

	if built.String() != expected.String() {
		t.Errorf("got %s, want %s", built, &expected)
	}
}
