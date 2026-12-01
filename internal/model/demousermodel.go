package model

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ DemoUserModel = (*customDemoUserModel)(nil)

type (
	// DemoUserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDemoUserModel.
	DemoUserModel interface {
		demoUserModel
	}

	customDemoUserModel struct {
		*defaultDemoUserModel
	}
)

// NewDemoUserModel returns a model for the database table.
func NewDemoUserModel(conn sqlx.SqlConn) DemoUserModel {
	return &customDemoUserModel{
		defaultDemoUserModel: newDemoUserModel(conn),
	}
}

func (d *DemoUser) IsEmpty() bool {
	return d.Id == 0
}
