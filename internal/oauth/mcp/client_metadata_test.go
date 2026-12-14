package mcpoauth

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClientMetadataDocument(t *testing.T) {
	body, err := os.ReadFile("../../../docs/oauth/client.json")
	require.NoError(t, err)

	var document struct {
		ClientID                string   `json:"client_id"`
		ClientName              string   `json:"client_name"`
		ClientURI               string   `json:"client_uri"`
		ApplicationType         string   `json:"application_type"`
		RedirectURIs            []string `json:"redirect_uris"`
		GrantTypes              []string `json:"grant_types"`
		ResponseTypes           []string `json:"response_types"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	}
	require.NoError(t, json.Unmarshal(body, &document))
	require.Equal(t, defaultClientMetadataDocumentURL, document.ClientID)
	require.Equal(t, "Crush", document.ClientName)
	require.Equal(t, "https://crush.charm.land", document.ClientURI)
	require.Equal(t, "native", document.ApplicationType)
	require.Equal(t, []string{"http://localhost/callback", "http://127.0.0.1/callback"}, document.RedirectURIs)
	require.Equal(t, []string{"authorization_code", "refresh_token"}, document.GrantTypes)
	require.Equal(t, []string{"code"}, document.ResponseTypes)
	require.Equal(t, "none", document.TokenEndpointAuthMethod)
}
