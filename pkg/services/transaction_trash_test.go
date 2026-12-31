package services

import (
	"github.com/gin-gonic/gin"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/storage"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func trashTestContext(t *testing.T) *core.WebContext {
	t.Helper()
	old := *datastore.Container
	t.Cleanup(func() { *datastore.Container = old })
	require.NoError(t, datastore.InitializeDataStore(&settings.Config{DatabaseConfig: &settings.DatabaseConfig{DatabaseType: settings.Sqlite3DbType, DatabasePath: filepath.Join(t.TempDir(), "trash.db"), MaxOpenConnection: 1}}))
	require.NoError(t, Transactions.UserDataDB(1).SyncStructs(&models.User{}, &models.Account{}, &models.Transaction{}, &models.TransactionCategory{}, &models.TransactionTag{}, &models.TransactionTagIndex{}, &models.TransactionPictureInfo{}, &models.TransactionNotes{}))
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest("POST", "/", nil)
	ctx.Request.Header.Set(core.ClientTimezoneOffsetHeaderName, "0")
	c := &core.WebContext{Context: ctx}
	_, err := Transactions.UserDB().NewSession(c).Insert(&models.User{Uid: 1, Username: "trash-test", Email: "trash@test.invalid", TransactionEditScope: models.TRANSACTION_EDIT_SCOPE_ALL})
	require.NoError(t, err)
	_, err = Transactions.UserDataDB(1).NewSession(c).Insert(&models.Account{AccountId: 1, Uid: 1, Balance: 10000}, &models.Account{AccountId: 2, Uid: 1, Balance: 20000})
	require.NoError(t, err)
	return c
}
func trashBalance(t *testing.T, c core.Context, id int64) int64 {
	t.Helper()
	a := &models.Account{}
	ok, err := Transactions.UserDataDB(1).NewSession(c).ID(id).Get(a)
	require.NoError(t, err)
	require.True(t, ok)
	return a.Balance
}
func TestTransactionTrashRestoreBalances(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  models.TransactionDbType
		delta int64
	}{
		{"income", models.TRANSACTION_DB_TYPE_INCOME, 500}, {"expense", models.TRANSACTION_DB_TYPE_EXPENSE, -500}, {"balance", models.TRANSACTION_DB_TYPE_MODIFY_BALANCE, 700}, {"transfer", models.TRANSACTION_DB_TYPE_TRANSFER_OUT, -500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := trashTestContext(t)
			now := time.Now().Unix()
			tx := &models.Transaction{TransactionId: 10, TransactionTime: 100, Uid: 1, Deleted: true, DeletedUnixTime: now, AccountId: 1, Type: tc.kind, Amount: 500}
			if tc.kind == models.TRANSACTION_DB_TYPE_MODIFY_BALANCE {
				tx.RelatedAccountAmount = 700
			}
			if tc.kind == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
				tx.RelatedId = 11
				tx.RelatedAccountId = 2
				tx.RelatedAccountAmount = 800
			}
			_, err := Transactions.UserDataDB(1).NewSession(c).Insert(tx)
			require.NoError(t, err)
			if tx.RelatedId != 0 {
				_, err = Transactions.UserDataDB(1).NewSession(c).Insert(&models.Transaction{TransactionId: 11, TransactionTime: 110, Uid: 1, Deleted: true, DeletedUnixTime: now, Type: models.TRANSACTION_DB_TYPE_TRANSFER_IN, RelatedId: 10, AccountId: 2, RelatedAccountId: 1})
				require.NoError(t, err)
			}
			_, err = Transactions.UserDataDB(1).NewSession(c).Insert(&models.TransactionNotes{TransactionId: 10, Uid: 1, Deleted: true, DeletedUnixTime: now, Content: []byte("retained")})
			require.NoError(t, err)
			require.Error(t, Transactions.RestoreTransaction(c, 2, 10))
			require.NoError(t, Transactions.RestoreTransaction(c, 1, 10))
			require.Equal(t, int64(10000)+tc.delta, trashBalance(t, c, 1))
			if tx.RelatedId != 0 {
				require.Equal(t, int64(20800), trashBalance(t, c, 2))
			}
			note := &models.TransactionNotes{}
			ok, err := Transactions.UserDataDB(1).NewSession(c).ID(10).Get(note)
			require.NoError(t, err)
			require.True(t, ok)
			require.False(t, note.Deleted)
			require.Error(t, Transactions.RestoreTransaction(c, 1, 10))
			require.Equal(t, int64(10000)+tc.delta, trashBalance(t, c, 1))
		})
	}
}
func TestTransactionTrashExpiryAndPurge(t *testing.T) {
	c := trashTestContext(t)
	now := time.Now().Unix()
	cutoff := now - int64(TransactionTrashRetention/time.Second)
	for _, tx := range []*models.Transaction{
		{TransactionId: 10, TransactionTime: 100, Uid: 1, Deleted: true, DeletedUnixTime: cutoff - 1},
		{TransactionId: 11, TransactionTime: 110, Uid: 1, Deleted: true, DeletedUnixTime: now},
		{TransactionId: 12, TransactionTime: 120, Uid: 1, Deleted: false, DeletedUnixTime: cutoff - 1},
		{TransactionId: 13, TransactionTime: 130, Uid: 2, Deleted: true, DeletedUnixTime: now},
	} {
		_, err := Transactions.UserDataDB(1).NewSession(c).Insert(tx)
		require.NoError(t, err)
	}
	_, err := Transactions.UserDataDB(1).NewSession(c).Insert(&models.TransactionNotes{TransactionId: 10, Uid: 1, Deleted: true, Content: []byte("expired")})
	require.NoError(t, err)
	rows, err := Transactions.ListTransactionTrash(c, 1)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, int64(11), rows[0].ID)
	require.Error(t, Transactions.RestoreTransaction(c, 1, 10))
	require.NoError(t, Transactions.PurgeExpiredTransactionTrash(c))
	for _, id := range []int64{11, 12, 13} {
		ok, err := Transactions.UserDataDB(1).NewSession(c).ID(id).Exist(&models.Transaction{})
		require.NoError(t, err)
		require.True(t, ok)
	}
	ok, err := Transactions.UserDataDB(1).NewSession(c).ID(10).Exist(&models.Transaction{})
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = Transactions.UserDataDB(1).NewSession(c).ID(10).Exist(&models.TransactionNotes{})
	require.NoError(t, err)
	require.False(t, ok)
	require.NoError(t, Transactions.PurgeExpiredTransactionTrash(c))
}

func TestTransactionTrashRestoreRollsBackMissingTransfer(t *testing.T) {
	c := trashTestContext(t)
	_, err := Transactions.UserDataDB(1).NewSession(c).Insert(&models.Transaction{TransactionId: 10, TransactionTime: 100, Uid: 1, AccountId: 1, RelatedAccountId: 2, RelatedId: 11, Type: models.TRANSACTION_DB_TYPE_TRANSFER_OUT, Amount: 500, RelatedAccountAmount: 800, Deleted: true, DeletedUnixTime: time.Now().Unix()})
	require.NoError(t, err)
	require.Error(t, Transactions.RestoreTransaction(c, 1, 10))
	require.Equal(t, int64(10000), trashBalance(t, c, 1))
	require.Equal(t, int64(20000), trashBalance(t, c, 2))
	tx := &models.Transaction{}
	ok, err := Transactions.UserDataDB(1).NewSession(c).ID(10).Get(tx)
	require.NoError(t, err)
	require.True(t, ok)
	require.True(t, tx.Deleted)
}

func seedTrashTransactions(t *testing.T, c core.Context, rows ...*models.Transaction) {
	t.Helper()
	for _, tx := range rows {
		tx.TransactionTime = tx.TransactionId * 10
		tx.DeletedUnixTime = time.Now().Unix()
		_, err := Transactions.UserDataDB(1).NewSession(c).Insert(tx)
		require.NoError(t, err)
	}
}
func TestTransactionTrashBatchRestoreAtomic(t *testing.T) {
	c := trashTestContext(t)
	seedTrashTransactions(t, c, &models.Transaction{TransactionId: 10, Uid: 1, AccountId: 1, Type: models.TRANSACTION_DB_TYPE_INCOME, Amount: 500, Deleted: true}, &models.Transaction{TransactionId: 11, Uid: 1, AccountId: 1, Type: models.TRANSACTION_DB_TYPE_EXPENSE, Amount: 200, Deleted: true}, &models.Transaction{TransactionId: 12, Uid: 2, AccountId: 1, Type: models.TRANSACTION_DB_TYPE_INCOME, Amount: 900, Deleted: true})
	require.Error(t, Transactions.RestoreTransactions(c, 1, []int64{10, 12}))
	require.Equal(t, int64(10000), trashBalance(t, c, 1))
	rows, err := Transactions.ListTransactionTrash(c, 1)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.NoError(t, Transactions.RestoreTransactions(c, 1, []int64{10, 11, 10}))
	require.Equal(t, int64(10300), trashBalance(t, c, 1))
	require.Error(t, Transactions.RestoreTransactions(c, 1, []int64{10, 11}))
	require.Equal(t, int64(10300), trashBalance(t, c, 1))
}
func TestTransactionTrashPermanentDeleteScopeAndAtomicity(t *testing.T) {
	c := trashTestContext(t)
	seedTrashTransactions(t, c, &models.Transaction{TransactionId: 10, Uid: 1, AccountId: 1, Type: models.TRANSACTION_DB_TYPE_EXPENSE, Deleted: true}, &models.Transaction{TransactionId: 11, Uid: 2, Deleted: true}, &models.Transaction{TransactionId: 12, Uid: 1, Deleted: false})
	for _, ids := range [][]int64{{10, 11}, {10, 12}, {10, 999}} {
		require.Error(t, Transactions.PermanentlyDeleteTransactions(c, 1, ids))
		ok, err := Transactions.UserDataDB(1).NewSession(c).ID(10).Exist(&models.Transaction{})
		require.NoError(t, err)
		require.True(t, ok)
	}
	require.NoError(t, Transactions.PermanentlyDeleteTransactions(c, 1, []int64{10, 10}))
	require.Error(t, Transactions.RestoreTransaction(c, 1, 10))
	require.Equal(t, int64(10000), trashBalance(t, c, 1))
	for _, id := range []int64{11, 12} {
		ok, err := Transactions.UserDataDB(1).NewSession(c).ID(id).Exist(&models.Transaction{})
		require.NoError(t, err)
		require.True(t, ok)
	}
}
func TestTransactionTrashPermanentDeleteTransferAndPictures(t *testing.T) {
	c := trashTestContext(t)
	old := *storage.Container
	t.Cleanup(func() { *storage.Container = old })
	root := t.TempDir()
	require.NoError(t, storage.InitializeStorageContainer(&settings.Config{EnableTransactionPictures: true, StorageType: settings.LocalFileSystemObjectStorageType, LocalFileSystemPath: root}))
	seedTrashTransactions(t, c, &models.Transaction{TransactionId: 10, Uid: 1, AccountId: 1, RelatedAccountId: 2, RelatedId: 11, Type: models.TRANSACTION_DB_TYPE_TRANSFER_OUT, Deleted: true}, &models.Transaction{TransactionId: 11, Uid: 1, AccountId: 2, RelatedAccountId: 1, RelatedId: 10, Type: models.TRANSACTION_DB_TYPE_TRANSFER_IN, Deleted: true}, &models.Transaction{TransactionId: 12, Uid: 1, Type: models.TRANSACTION_DB_TYPE_EXPENSE, Deleted: true})
	require.NoError(t, os.MkdirAll(filepath.Join(root, "transaction", "1"), 0700))
	for _, id := range []int64{10, 11, 12} {
		_, err := Transactions.UserDataDB(1).NewSession(c).Insert(&models.TransactionPictureInfo{PictureId: id, Uid: 1, TransactionId: id, Deleted: true, PictureExtension: "png"}, &models.TransactionNotes{TransactionId: id, Uid: 1, Deleted: true}, &models.TransactionTagIndex{TagIndexId: id, Uid: 1, TransactionId: id, Deleted: true})
		require.NoError(t, err)
	}
	for _, name := range []string{"10.png", "11.png", "12.png"} {
		require.NoError(t, os.WriteFile(filepath.Join(root, "transaction", "1", name), []byte("fixture"), 0600))
	}
	require.NoError(t, Transactions.PermanentlyDeleteTransactions(c, 1, []int64{10}))
	for _, id := range []int64{10, 11} {
		for _, model := range []any{&models.Transaction{}, &models.TransactionNotes{}, &models.TransactionPictureInfo{}, &models.TransactionTagIndex{}} {
			ok, err := Transactions.UserDataDB(1).NewSession(c).ID(id).Exist(model)
			require.NoError(t, err)
			require.False(t, ok)
		}
	}
	for _, name := range []string{"10.png", "11.png"} {
		_, err := os.Stat(filepath.Join(root, "transaction", "1", name))
		require.True(t, os.IsNotExist(err))
	}
	_, err := os.Stat(filepath.Join(root, "transaction", "1", "12.png"))
	require.NoError(t, err)
	require.Equal(t, int64(10000), trashBalance(t, c, 1))
	require.Equal(t, int64(20000), trashBalance(t, c, 2))
}
func TestTransactionTrashPictureCleanupRetry(t *testing.T) {
	c := trashTestContext(t)
	old := *storage.Container
	t.Cleanup(func() { *storage.Container = old })
	*storage.Container = storage.StorageContainer{}
	seedTrashTransactions(t, c, &models.Transaction{TransactionId: 10, Uid: 1, AccountId: 1, Type: models.TRANSACTION_DB_TYPE_EXPENSE, Deleted: true})
	_, err := Transactions.UserDataDB(1).NewSession(c).Insert(&models.TransactionPictureInfo{PictureId: 10, Uid: 1, TransactionId: 10, Deleted: true, PictureExtension: "png"})
	require.NoError(t, err)
	require.NoError(t, Transactions.PermanentlyDeleteTransactions(c, 1, []int64{10}))
	ok, err := Transactions.UserDataDB(1).NewSession(c).ID(10).Exist(&models.TransactionPictureInfo{})
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, storage.InitializeStorageContainer(&settings.Config{EnableTransactionPictures: true, StorageType: settings.LocalFileSystemObjectStorageType, LocalFileSystemPath: t.TempDir()}))
	require.NoError(t, Transactions.PurgeExpiredTransactionTrash(c))
	ok, err = Transactions.UserDataDB(1).NewSession(c).ID(10).Exist(&models.TransactionPictureInfo{})
	require.NoError(t, err)
	require.False(t, ok)
}
func TestTransactionTrashRejectInvalidSelections(t *testing.T) {
	for _, ids := range [][]int64{nil, {}, {-1}, {0}, make([]int64, 501)} {
		_, err := normalizeTrashIDs(ids)
		require.Error(t, err)
	}
}
