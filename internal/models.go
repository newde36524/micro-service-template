package internal

import (
	"errors"
	"fmt"
	"micro-service-template/internal/conf"
	"micro-service-template/internal/model"
	"reflect"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/syncx"
)

var (
	ErrCacheErrNotFound = errors.New("cache data not found")
)

type Models struct {
	conn sqlx.SqlConn
	cc   cache.Cache
	//todo 定义每一个model的实例字段
	DemoUserModel model.DemoUserModel
}

func NewModels(cacheConf cache.CacheConf, dbConf conf.DBConf) *Models {
	conn := dbConf.NewMysql()
	cc := cache.New(cacheConf, syncx.NewSingleFlight(), cache.NewStat("apic"), ErrCacheErrNotFound)
	result := &Models{
		conn: conn,
		cc:   cc,
	}
	return result.generate()
}

// generate 初始化每一个model
func (m *Models) generate() *Models {
	//对每个model实例字段初始化
	m.DemoUserModel = model.NewDemoUserModel(m.conn)
	return m.checkNil()
}

// checkNil 检查是否有没赋值model字段
func (m *Models) checkNil() *Models {
	sVal := reflect.ValueOf(m).Elem()
	stype := sVal.Type()
	for i := 0; i < sVal.NumField(); i++ {
		if sVal.Field(i).IsZero() {
			panic(fmt.Sprintf("Field %s is nil.\n", stype.Field(i).Name))
		}
	}
	return m
}
