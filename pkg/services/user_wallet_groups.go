package services

import (
	"encoding/json/v2"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

type UserWalletGroupsService struct {
	ServiceUsingDB
}

var UserWalletGroups = &UserWalletGroupsService{ServiceUsingDB{container: datastore.Container}}

func (s *UserWalletGroupsService) Get(c core.Context, uid int64) ([]models.WalletGroup, error) {
	groups := []models.WalletGroup{}
	row := &models.UserWalletGroups{}
	found, err := s.UserDB().NewSession(c).ID(uid).Get(row)
	if err != nil || !found {
		return groups, err
	}
	err = json.Unmarshal(row.Content, &groups)
	return groups, err
}

func (s *UserWalletGroupsService) Save(c core.Context, uid int64, groups []models.WalletGroup) error {
	content, err := json.Marshal(groups)
	if err != nil {
		return err
	}

	return s.UserDB().DoTransaction(c, func(session datastore.DatabaseSession) error {
		row := &models.UserWalletGroups{Uid: uid, Content: content}
		exists, err := session.ID(uid).Exist(&models.UserWalletGroups{})
		if err != nil {
			return err
		}

		if exists {
			_, err = session.ID(uid).Cols("content").Update(row)
		} else {
			_, err = session.Insert(row)
		}
		return err
	})
}
