
#### 项目介绍

当前项目是基于go-zero框架，使用redis、mysql、kafka中间件来实现的后端项目模板。

#### 需要实现的需求

1. `client`项目中新增用户登录接口，返回JWT实现
2. 提供一个JWT数据解析接口，返回具体信息
3. 新增websocket示例，实现echo服务，回复用户发送的任何内容
4. 实现基于go-zero、redis、asynq来实现分布式锁


```Go

// DecreaseUserCnt 原子扣减群成员人数，最低扣到 0。
func (m *customMchGroupModel) DecreaseUserCnt(ctx context.Context, session sqlx.Session, mchGroupId, cnt int64) error {
	update := squirrel.Update(m.table).
		Set("user_cnt", squirrel.Expr("GREATEST(user_cnt - ?, 0)", cnt)).
		Where(squirrel.Eq{"`id`": mchGroupId, "`del_state`": globalkey.DelStateNo})
	_, err := m.UpdateBuilderCtx(ctx, session, update)
	return err
}

// DeleteSoft 重写生成实现：del_state 置为记录自身 id，保证含 del_state 的唯一键可重复软删。
func (m *customMchGroupModel) DeleteSoft(ctx context.Context, session sqlx.Session, data *MchGroup) error {
	update := squirrel.Update(m.table).
		Set("del_state", data.Id).
		Set("delete_time", time.Now()).
		Where(squirrel.Eq{"`id`": data.Id, "`del_state`": globalkey.DelStateNo})
	_, err := m.UpdateBuilderCtx(ctx, session, update)
	return err
}
```
