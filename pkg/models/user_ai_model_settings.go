package models

// UserAIModelSettings stores the model profiles owned by one user.
type UserAIModelSettings struct {
	Uid      int64  `xorm:"PK"`
	Revision int64  `xorm:"NOT NULL"`
	Content  []byte `xorm:"BLOB NOT NULL"`
}
