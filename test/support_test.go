package bookoverflow_test

import (
	"net/http"
	"testing"

	"github.com/deployagram/deployagram-go-bookoverflow-gotest-httpmock-franzgo-demo/bookoverflow"
	"github.com/deployagram/deployagram-go-bookoverflow-gotest-httpmock-franzgo-demo/internal/registry"
	"github.com/deployagram/deployagram-go/gotest"
	"github.com/deployagram/deployagram-go/httpmock"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
	jarcoal "github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"
)

// topicBase is Deployagram's qualified name for the cross-org topic BookOverflow writes to.
const topicBase = "ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic"

// classicBooksURL is where BookOverflow asks ClassicBooks for a book. httpmock answers it.
const classicBooksURL = "http://classicbooks.test:8080"

// testClient calls BookOverflow. It is not affected by httpmock, which is active during a test.
var testClient = http.DefaultClient

var refactoring = bookoverflow.BookSuggestion{
	Name:    "Refactoring",
	Edition: "1st",
	Format:  "paperback",
	Authors: []string{"Fowler Martin", "Beck Kent"},
}

var expectedSuggestion = bookoverflow.SuggestionMessage{
	Email:      "vitest@nodejs.com",
	Suggestion: refactoring,
}

// givenClassicBooksAnswers stubs ClassicBooks' random-book endpoint with book. Calls that match no stub still reach
// the network, so the Collector is reachable during a test.
func givenClassicBooksAnswers(t *testing.T, book bookoverflow.BookSuggestion) {
	t.Helper()
	jarcoal.Activate()
	t.Cleanup(jarcoal.DeactivateAndReset)
	jarcoal.RegisterNoResponder(jarcoal.InitialTransport.RoundTrip)
	responder, err := jarcoal.NewJsonResponder(http.StatusOK, book)
	require.NoError(t, err)
	recorder := httpmock.NewRecorder(gotest.Environment().Logger, "BookOverflow")
	recorder.Stub(http.MethodGet, classicBooksURL+"/ClassicBooks/random",
		httpmock.Callee{Name: "ClassicBooks", Endpoint: "ClassicBooks/random"}, responder)
}

func schemaRegistry() *registry.Client {
	return registry.New(kafkastack.Current().RegistryURL)
}
