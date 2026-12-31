package api

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

func (a *TransactionsApi) TransactionTrashHandler(c *core.WebContext) (any, *errs.Error) {
	result, err := a.transactions.ListTransactionTrash(c, c.GetCurrentUid())
	if err != nil {
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}
	return result, nil
}
func (a *TransactionsApi) TransactionRestoreHandler(c *core.WebContext) (any, *errs.Error) {
	var req struct {
		ID int64 `json:"id,string" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	if err := a.transactions.RestoreTransaction(c, c.GetCurrentUid(), req.ID); err != nil {
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}
	return true, nil
}

type transactionTrashBatchRequest struct {
	IDs []string `json:"ids" binding:"required,min=1,max=500"`
}

func (a *TransactionsApi) TransactionBatchRestoreHandler(c *core.WebContext) (any, *errs.Error) {
	var req transactionTrashBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	ids, err := utils.StringArrayToInt64Array(req.IDs)
	if err != nil {
		return nil, errs.ErrTransactionIdInvalid
	}
	if err := a.transactions.RestoreTransactions(c, c.GetCurrentUid(), ids); err != nil {
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}
	return true, nil
}
func (a *TransactionsApi) TransactionTrashDeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req struct {
		transactionTrashBatchRequest
		Confirm bool `json:"confirm" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	ids, err := utils.StringArrayToInt64Array(req.IDs)
	if err != nil {
		return nil, errs.ErrTransactionIdInvalid
	}
	if err := a.transactions.PermanentlyDeleteTransactions(c, c.GetCurrentUid(), ids); err != nil {
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}
	return true, nil
}
