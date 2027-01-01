package google

import (
	"cmp"
	"net/http"
	"os"
	"testing"

	"github.com/earthboundkid/assert"
	"github.com/gophertools/requests/v2/reqtest"
	"github.com/spotlightpa/almanack/internal/almlog"
)

func TestTranslate(t *testing.T) {
	be := assert.FailsNow(t)
	almlog.UseTestLogger(t)
	svc := Service{
		projectID: cmp.Or(os.Getenv("ALMANACK_GOOGLE_PROJECT_ID"), "1")}
	ctx := t.Context()
	cl := *http.DefaultClient
	cl.Transport = reqtest.Replay("testdata")
	if os.Getenv("ALMANACK_GOOGLE_TEST_RECORD_REQUEST") != "" {
		gcl := be.OK(svc.TranslateClient(ctx))
		cl.Transport = reqtest.Record(gcl.Transport, "testdata")
	}
	translated := be.OK(svc.Translate(ctx, &cl, "text/plain", "Hello, World!"))
	be.
		EqualLength(translated, 1).
		Equal(translated[0], "¡Hola Mundo!")
}
