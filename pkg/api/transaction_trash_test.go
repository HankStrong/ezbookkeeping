package api

import (
	"github.com/gin-gonic/gin"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTransactionTrashDeleteRequiresConfirmationAndValidIDs(t *testing.T) {
	for _, body := range []string{`{"ids":["1"]}`, `{"ids":["1"],"confirm":false}`, `{"ids":[],"confirm":true}`, `{"ids":[1],"confirm":true}`, `{"ids":["invalid"],"confirm":true}`} {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest("POST", "/", strings.NewReader(body))
		ctx.Request.Header.Set("Content-Type", "application/json")
		_, err := (&TransactionsApi{}).TransactionTrashDeleteHandler(&core.WebContext{Context: ctx})
		require.NotNil(t, err)
	}
}

func TestTransactionTrashDeleteValidRequestStillRequiresAuthenticatedUser(t *testing.T) {
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{"ids":["1"],"confirm":true}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	_, err := (&TransactionsApi{transactions: services.Transactions}).TransactionTrashDeleteHandler(&core.WebContext{Context: ctx})
	require.Equal(t, errs.ErrUserIdInvalid, err)
}
