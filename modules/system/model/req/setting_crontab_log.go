// Package req
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/master/LICENSE

package req

type SettingCrontabLogSearch struct {
	CreatedAt []string `json:"created_at" dc:"创建日期范围，含首尾两天"`
	CrontabId int64    `json:"crontab_id"`
}
