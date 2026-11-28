package bookoverflow_test

import (
	"net/http"

	"github.com/deployagram/deployagram-go-bookoverflow-gotest-httpmock-franzgo-demo/bookoverflow"
	"github.com/deployagram/deployagram-go/callrecorder"
	"github.com/deployagram/deployagram-go/gotest"
)

// aliceA is the caller as the diagram names it: AppA (AliceA) belongs to another organisation, so its name is namespaced.
const aliceA = "ORG_ctm_01m1q5r0gwedsnynkkgtwywrxj:AliceA"

// callAsAliceA sends req as AliceA calls BookOverflow, and records the call to the Collector, as the test is not
// routed through the Proxy.
func callAsAliceA(req *http.Request) (*http.Response, error) {
	return callrecorder.New(gotest.Environment().Logger, aliceA, "BookOverflow").Do(testClient, req)
}

var _ = bookoverflow.New
