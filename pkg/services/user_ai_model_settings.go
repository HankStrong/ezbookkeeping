package services

import (
	"errors"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

type UserAIModelSettingsService struct {
	ServiceUsingDB
}

var UserAIModels = &UserAIModelSettingsService{ServiceUsingDB{container: datastore.Container}}

func (s *UserAIModelSettingsService) Get(c core.Context, uid int64) (*models.UserAIModelSettings, error) {
	row := &models.UserAIModelSettings{Uid: uid}
	found, err := s.UserDB().NewSession(c).ID(uid).Get(row)
	if !found || err != nil {
		return &models.UserAIModelSettings{Uid: uid}, err
	}
	return row, nil
}

func (s *UserAIModelSettingsService) Save(c core.Context, row *models.UserAIModelSettings, content []byte) error {
	next := &models.UserAIModelSettings{Uid: row.Uid, Revision: row.Revision + 1, Content: content}
	if row.Revision == 0 {
		_, err := s.UserDB().NewSession(c).Insert(next)
		return err
	}
	count, err := s.UserDB().NewSession(c).ID(row.Uid).Where("revision = ?", row.Revision).Cols("revision", "content").Update(next)
	if err == nil && count != 1 {
		return errors.New("model settings have changed")
	}
	return err
}
