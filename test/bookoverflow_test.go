package bookoverflow_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/deployagram/deployagram-go-bookoverflow-gotest-httpmock-franzgo-demo/bookoverflow"
	"github.com/stretchr/testify/require"
)

func TestBookOverflow(t *testing.T) {
	t.Run("suggestionIsPublished", func(t *testing.T) {
		topic := givenUniqueTopic(t)
		givenClassicBooksAnswers(t, refactoring)
		server := givenBookOverflowIsRunning(t, topic)

		response := whenSuggestionIsRequested(t, server.URL, "vitest@nodejs.com")

		thenResponseIsTheBook(t, response, refactoring)
		thenSuggestionIsOnKafka(t, topic, expectedSuggestion)
	})

	t.Run("rejectsARequestWithoutAnEmail", func(t *testing.T) {
		givenClassicBooksAnswers(t, refactoring)
		server := givenBookOverflowIsRunning(t, givenUniqueTopic(t))

		response := whenSuggestionIsRequested(t, server.URL, "")

		require.Equal(t, http.StatusBadRequest, response.StatusCode)
	})
}

func givenBookOverflowIsRunning(t *testing.T, topic string) *httptest.Server {
	t.Helper()
	app, err := bookoverflow.New(bookoverflow.Config{
		Brokers:         brokers,
		Topic:           topic,
		Registry:        schemaRegistry(),
		ClassicBooksURL: classicBooksURL,
	})
	require.NoError(t, err)
	t.Cleanup(func() { app.Close() })
	server := httptest.NewServer(app.Handler())
	t.Cleanup(server.Close)
	return server
}

func whenSuggestionIsRequested(t *testing.T, baseURL, email string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, baseURL+"/BookOverflow/suggestion?email="+email, nil)
	require.NoError(t, err)
	resp, err := testClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func thenResponseIsTheBook(t *testing.T, response *http.Response, expected bookoverflow.BookSuggestion) {
	t.Helper()
	require.Equal(t, http.StatusOK, response.StatusCode)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	var book bookoverflow.BookSuggestion
	require.NoError(t, json.Unmarshal(body, &book))
	require.Equal(t, expected, book)
}

func thenSuggestionIsOnKafka(t *testing.T, topic string, expected bookoverflow.SuggestionMessage) {
	t.Helper()
	actual := readOneSuggestion(t, brokers, topic, schemaRegistry())
	require.Equal(t, expected, actual)
}
