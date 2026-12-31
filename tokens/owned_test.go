//go:build !functional && !integration

package tokens_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/tokens"
	types "github.com/evcorehq/ocpi230types"
)

const (
	//nolint:gosec // Not a credential.
	tokenPath    = "/NL/TNM/012345678"
	appUserQuery = "?type=APP_USER"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
)

func TestGetToken_RoundTrips(t *testing.T) {
	t.Parallel()

	country := must[types.CiString2](t)(types.NewCiString2("NL"))
	party := must[types.CiString3](t)(types.NewCiString3("TNM"))
	uid := newUid(t)

	for _, test := range []struct {
		kind, want types.TokenType
		query      string
	}{
		{"", types.TokenTypeRFID, ""},
		{types.TokenTypeAppUser, types.TokenTypeAppUser, appUserQuery},
	} {
		sent := must[tokens.GetToken](t)(tokens.NewGetToken(
			tokens.GetTokenFields{
				CountryCode: country, PartyId: party, TokenUid: uid,
				Type: test.kind,
			},
		))
		checkRequest(t, sent, http.MethodGet, tokenPath+test.query, "")

		if sent.CountryCode() != country || sent.PartyId() != party ||
			sent.TokenUid() != uid || sent.Type() != test.want {
			t.Errorf("got %v", sent)
		}

		checkRead(t, tokens.ParseReceiver, sent, tokenPath+test.query)
	}
}

func TestGetToken_NeedsATypeThatCanBeRead(t *testing.T) {
	t.Parallel()

	_, err := tokens.NewGetToken(tokens.GetTokenFields{
		CountryCode: must[types.CiString2](t)(types.NewCiString2("NL")),
		PartyId:     must[types.CiString3](t)(types.NewCiString3("TNM")),
		TokenUid:    newUid(t),
		Type:        unreadableType,
	})
	checkFaults(t, err, types.ErrInvalidValue, typeName)
}

func TestReceiver_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var fields tokens.GetTokenFields

	names := []string{countryCodeName, partyIdName, tokenUidName}

	_, err := tokens.NewGetToken(fields)
	checkFaults(t, err, types.ErrEmptyValue, names...)

	got, err := tokens.ParseReceiver(
		http.MethodGet, "///", url.Values{typeName: {""}}, nil,
	)
	checkRefused(t, got, err, types.ErrEmptyValue)
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, tokenUidName, typeName,
	)
}

func TestParseReceiver_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path string
		want         error
	}{
		{http.MethodGet, "/NL/TNM", ocpi230messages.ErrUnknownRequest},
		{
			http.MethodGet, tokenPath + "/authorize",
			ocpi230messages.ErrUnknownRequest,
		},
		{http.MethodPost, tokenPath, ocpi230messages.ErrMethodNotAllowed},
		{http.MethodDelete, tokenPath, ocpi230messages.ErrMethodNotAllowed},
	} {
		got, err := tokens.ParseReceiver(test.method, test.path, nil, nil)
		checkRefused(t, got, err, test.want)
	}
}

func FuzzParseReceiver(f *testing.F) {
	f.Add(http.MethodGet, tokenPath, "", "")
	f.Add(http.MethodGet, "/NL/TNM/..", "type=%25", "")

	f.Fuzz(checkParser(tokens.ParseReceiver))
}
