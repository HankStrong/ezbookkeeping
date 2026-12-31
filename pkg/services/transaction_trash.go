package services

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"time"
)

const TransactionTrashRetention = 30 * 24 * time.Hour

type TrashTransaction struct {
	ID        int64  `json:"id,string"`
	Comment   string `json:"comment"`
	Amount    int64  `json:"amount"`
	DeletedAt int64  `json:"deletedAt"`
	ExpiresAt int64  `json:"expiresAt"`
}

func (s *TransactionService) ListTransactionTrash(c core.Context, uid int64) ([]*TrashTransaction, error) {
	rows := make([]*models.Transaction, 0)
	err := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=? AND deleted_unix_time>? AND type<>?", uid, true, time.Now().Add(-TransactionTrashRetention).Unix(), models.TRANSACTION_DB_TYPE_TRANSFER_IN).OrderBy("deleted_unix_time DESC").Limit(500).Find(&rows)
	result := make([]*TrashTransaction, 0, len(rows))
	for _, r := range rows {
		result = append(result, &TrashTransaction{r.TransactionId, r.Comment, r.Amount, r.DeletedUnixTime, r.DeletedUnixTime + int64(TransactionTrashRetention/time.Second)})
	}
	return result, err
}
func normalizeTrashIDs(ids []int64) ([]int64, error) {
	if len(ids) == 0 || len(ids) > 500 {
		return nil, errs.ErrTransactionIdInvalid
	}
	seen := make(map[int64]bool)
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, errs.ErrTransactionIdInvalid
		}
		if !seen[id] {
			result = append(result, id)
			seen[id] = true
		}
	}
	return result, nil
}
func (s *TransactionService) RestoreTransaction(c *core.WebContext, uid, id int64) error {
	return s.RestoreTransactions(c, uid, []int64{id})
}

// RestoreTransactions restores the entire selection atomically, including balances.
func (s *TransactionService) RestoreTransactions(c *core.WebContext, uid int64, ids []int64) error {
	ids, err := normalizeTrashIDs(ids)
	if err != nil {
		return err
	}
	user, err := Users.GetUserById(c, uid)
	if err != nil {
		return err
	}
	zone, err := c.GetClientTimezone()
	if err != nil {
		return err
	}
	return s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		for _, id := range ids {
			if err := s.restoreTransaction(c, sess, user, zone, uid, id); err != nil {
				return err
			}
		}
		return nil
	})
}
func (s *TransactionService) restoreTransaction(c core.Context, sess datastore.DatabaseSession, user *models.User, zone *time.Location, uid, id int64) error {

	t := &models.Transaction{}
	has, err := sess.ID(id).Where("uid=? AND deleted=? AND deleted_unix_time>?", uid, true, time.Now().Add(-TransactionTrashRetention).Unix()).Get(t)
	if err != nil {
		return err
	}
	if !has {
		return errs.ErrTransactionNotFound
	}
	if t.Type == models.TRANSACTION_DB_TYPE_TRANSFER_IN {
		return errs.ErrTransactionTypeInvalid
	}
	source, destination, err := s.getAccountModels(sess, t)
	if err != nil {
		return err
	}
	if source.Hidden || (destination != nil && destination.Hidden) {
		return errs.ErrCannotUseHiddenAccount
	}
	if source.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || (destination != nil && destination.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS) {
		return errs.ErrAccountIdInvalid
	}
	if !user.CanEditTransactionByTransactionTime(t.TransactionTime, zone, source, destination) {
		return errs.ErrCannotDeleteTransactionWithThisTransactionTime
	}
	if t.CategoryId > 0 {
		ok, e := sess.ID(t.CategoryId).Where("uid=? AND deleted=?", uid, false).Exist(&models.TransactionCategory{})
		if e != nil {
			return e
		}
		if !ok {
			return errs.ErrOperationFailed
		}
	}
	var tags []*models.TransactionTagIndex
	if err := sess.Where("uid=? AND transaction_id=? AND deleted=? AND deleted_unix_time=?", uid, id, true, t.DeletedUnixTime).Find(&tags); err != nil {
		return err
	}
	for _, tag := range tags {
		ok, err := sess.ID(tag.TagId).Where("uid=? AND deleted=?", uid, false).Exist(&models.TransactionTag{})
		if err != nil {
			return err
		}
		if !ok {
			return errs.ErrOperationFailed
		}
	}
	// Claim the deleted row before touching balances; concurrent restores cannot apply twice.
	n, err := sess.ID(id).Where("uid=? AND deleted=?", uid, true).Cols("deleted", "deleted_unix_time").Update(&models.Transaction{})
	if err != nil {
		return err
	}
	if n != 1 {
		return errs.ErrTransactionNotFound
	}
	ids := []int64{id}
	if t.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
		n, err = sess.ID(t.RelatedId).Where("uid=? AND deleted=? AND related_id=? AND type=? AND deleted_unix_time=?", uid, true, id, models.TRANSACTION_DB_TYPE_TRANSFER_IN, t.DeletedUnixTime).Cols("deleted", "deleted_unix_time").Update(&models.Transaction{})
		if err != nil {
			return err
		}
		if n != 1 {
			return errs.ErrTransactionNotFound
		}
		ids = append(ids, t.RelatedId)
	}
	var delta int64
	switch t.Type {
	case models.TRANSACTION_DB_TYPE_MODIFY_BALANCE:
		delta = t.RelatedAccountAmount
	case models.TRANSACTION_DB_TYPE_INCOME:
		delta = t.Amount
	case models.TRANSACTION_DB_TYPE_EXPENSE, models.TRANSACTION_DB_TYPE_TRANSFER_OUT:
		delta = -t.Amount
	default:
		return errs.ErrTransactionTypeInvalid
	}
	source.UpdatedUnixTime = time.Now().Unix()
	if n, err := s.updateAccountBalance(sess, source, delta); err != nil {
		return err
	} else if n != 1 {
		return errs.ErrOperationFailed
	}
	if t.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
		destination.UpdatedUnixTime = time.Now().Unix()
		if n, err := s.updateAccountBalance(sess, destination, t.RelatedAccountAmount); err != nil {
			return err
		} else if n != 1 {
			return errs.ErrOperationFailed
		}
	}
	// Only restore associated records deleted with this transaction, not attachments removed earlier.
	for _, model := range []any{&models.TransactionTagIndex{}, &models.TransactionPictureInfo{}, &models.TransactionNotes{}} {
		if _, err := sess.In("transaction_id", ids).Where("uid=? AND deleted=? AND deleted_unix_time=?", uid, true, t.DeletedUnixTime).Cols("deleted", "deleted_unix_time").Update(model); err != nil {
			return err
		}
	}
	return nil
}

// deleteTrashRows leaves picture tombstones until physical file removal succeeds.
// This keeps database rollback independent of irreversible storage operations.
func deleteTrashRows(sess datastore.DatabaseSession, uid int64, ids []int64) error {
	for _, id := range ids {
		n, err := sess.ID(id).Where("uid=? AND deleted=?", uid, true).Delete(&models.Transaction{})
		if err != nil {
			return err
		}
		if n != 1 {
			return errs.ErrTransactionNotFound
		}
		for _, model := range []any{&models.TransactionTagIndex{}, &models.TransactionNotes{}} {
			if _, err := sess.Where("uid=? AND transaction_id=?", uid, id).Delete(model); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *TransactionService) PermanentlyDeleteTransactions(c core.Context, uid int64, ids []int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}
	ids, err := normalizeTrashIDs(ids)
	if err != nil {
		return err
	}
	allIDs := append([]int64(nil), ids...)
	err = s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		for _, id := range ids {
			t := &models.Transaction{}
			ok, err := sess.ID(id).Where("uid=? AND deleted=?", uid, true).Get(t)
			if err != nil {
				return err
			}
			if !ok {
				return errs.ErrTransactionNotFound
			}
			if t.Type == models.TRANSACTION_DB_TYPE_TRANSFER_IN {
				return errs.ErrTransactionTypeInvalid
			}
			if t.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
				pair := &models.Transaction{}
				ok, err := sess.ID(t.RelatedId).Where("uid=? AND deleted=? AND related_id=? AND type=? AND deleted_unix_time=?", uid, true, id, models.TRANSACTION_DB_TYPE_TRANSFER_IN, t.DeletedUnixTime).Get(pair)
				if err != nil {
					return err
				}
				if !ok {
					return errs.ErrTransactionNotFound
				}
				allIDs = append(allIDs, t.RelatedId)
			}
		}
		return deleteTrashRows(sess, uid, allIDs)
	})
	if err != nil {
		return err
	}
	// Failed file removals remain inaccessible and are retried by the daily cleanup.
	var pictures []*models.TransactionPictureInfo
	if err := s.UserDataDB(uid).NewSession(c).Where("uid=?", uid).In("transaction_id", allIDs).Find(&pictures); err != nil {
		log.Errorf(c, "[transaction_trash] reading pending pictures failed: %s", err)
		return nil
	}
	for _, picture := range pictures {
		if err := s.removeTrashPicture(c, s.UserDataDB(uid), picture); err != nil {
			log.Errorf(c, "[transaction_trash] removing picture failed: %s", err)
		}
	}
	return nil
}
func (s *TransactionService) removeTrashPicture(c core.Context, db datastore.Database, p *models.TransactionPictureInfo) error {
	if err := TransactionPictures.DeleteTransactionPicture(c, p.Uid, p.PictureId, p.PictureExtension); err != nil {
		return err
	}
	_, err := db.NewSession(c).ID(p.PictureId).Where("uid=? AND deleted=?", p.Uid, true).Delete(&models.TransactionPictureInfo{})
	return err
}
func (s *TransactionService) PurgeExpiredTransactionTrash(c core.Context) error {
	cutoff := time.Now().Add(-TransactionTrashRetention).Unix()
	for i := 0; i < s.UserDataDBCount(); i++ {
		db := s.UserDataDBByIndex(i)
		for {
			var rows []*models.Transaction
			if err := db.NewSession(c).Where("deleted=? AND deleted_unix_time>0 AND deleted_unix_time<=?", true, cutoff).Limit(200).Find(&rows); err != nil {
				return err
			}
			if len(rows) == 0 {
				break
			}
			if err := db.DoTransaction(c, func(sess datastore.DatabaseSession) error {
				for _, t := range rows {
					// Claim only expired rows; restored or newly deleted rows must survive.
					n, err := sess.ID(t.TransactionId).Where("uid=? AND deleted=? AND deleted_unix_time<=?", t.Uid, true, cutoff).Delete(&models.Transaction{})
					if err != nil {
						return err
					}
					if n == 0 {
						continue
					}
					for _, m := range []any{&models.TransactionTagIndex{}, &models.TransactionNotes{}} {
						if _, err := sess.Where("uid=? AND transaction_id=?", t.Uid, t.TransactionId).Delete(m); err != nil {
							return err
						}
					}
				}
				return nil
			}); err != nil {
				return err
			}
		}
		// Scan by primary key so retained pictures cannot starve pending cleanup.
		var lastID int64
		for {
			var pictures []*models.TransactionPictureInfo
			if err := db.NewSession(c).Where("deleted=? AND transaction_id>0 AND picture_id>?", true, lastID).OrderBy("picture_id").Limit(200).Find(&pictures); err != nil {
				return err
			}
			if len(pictures) == 0 {
				break
			}
			for _, p := range pictures {
				lastID = p.PictureId
				exists, err := db.NewSession(c).ID(p.TransactionId).Where("uid=?", p.Uid).Exist(&models.Transaction{})
				if err != nil {
					return err
				}
				if exists {
					continue
				}
				if err := s.removeTrashPicture(c, db, p); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
