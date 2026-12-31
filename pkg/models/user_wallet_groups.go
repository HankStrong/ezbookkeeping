package models

type UserWalletGroups struct {
	Uid     int64  `xorm:"PK"`
	Content []byte `xorm:"BLOB NOT NULL"`
}

type WalletGroup struct {
	Name       string   `json:"name"`
	AccountIds []string `json:"accountIds"`
}
