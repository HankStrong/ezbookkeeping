package api

import (
	"strconv"
	"strings"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

func (a *AccountsApi) WalletGroupsGetHandler(c *core.WebContext) (any, *errs.Error) {
	groups, err := services.UserWalletGroups.Get(c, c.GetCurrentUid())
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	return groups, nil
}

func (a *AccountsApi) WalletGroupsUpdateHandler(c *core.WebContext) (any, *errs.Error) {
	var request struct {
		Groups []models.WalletGroup `json:"groups" binding:"max=20"`
	}
	if c.ShouldBindJSON(&request) != nil || request.Groups == nil {
		return nil, errs.ErrParameterInvalid
	}
	uid := c.GetCurrentUid()
	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	allowed := make(map[string]bool, len(accounts))
	for _, account := range accounts {
		allowed[strconv.FormatInt(account.AccountId, 10)] = true
	}

	names := make(map[string]bool, len(request.Groups))
	for i := range request.Groups {
		group := &request.Groups[i]
		group.Name = strings.TrimSpace(group.Name)
		normalized := strings.ToLower(group.Name)
		if group.Name == "" || len([]rune(group.Name)) > 40 || names[normalized] || len(group.AccountIds) > 300 {
			return nil, errs.ErrParameterInvalid
		}
		names[normalized] = true
		if group.AccountIds == nil {
			group.AccountIds = []string{}
		}
		for _, id := range group.AccountIds {
			if !allowed[id] {
				return nil, errs.ErrParameterInvalid
			}
			delete(allowed, id)
		}
	}
	if err := services.UserWalletGroups.Save(c, uid, request.Groups); err != nil {
		return nil, errs.ErrOperationFailed
	}
	return request.Groups, nil
}
