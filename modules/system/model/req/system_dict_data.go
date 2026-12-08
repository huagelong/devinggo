// Package req
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package req

type SystemDictDataSearch struct {
	TypeId    int64    `json:"type_id"`
	Code      string   `json:"code"`
	Codes     string   `json:"codes"`
	Status    int      `json:"status"`
	Value     string   `json:"value" dc:"值模糊搜索，英文字母不区分大小写"`
	Label     string   `json:"label" dc:"标签模糊搜索，英文字母不区分大小写"`
	CreatedAt []string `json:"created_at" dc:"created at"`
}

type SystemDictDataSave struct {
	TypeId int64  `json:"type_id" v:"required"`
	Code   string `json:"code" v:"required"`
	Value  string `json:"value" v:"required"`
	Label  string `json:"label" v:"required"`
	Sort   int    `json:"sort" v:"required"`
	Status int    `json:"status" v:"required"`
	Remark string `json:"remark"`
}

type SystemDictDataUpdate struct {
	Id     int64  `json:"id" v:"required"`
	Code   string `json:"code" v:"required"`
	Value  string `json:"value" v:"required"`
	Label  string `json:"label" v:"required"`
	Sort   int    `json:"sort" v:"required"`
	Status int    `json:"status" v:"required"`
	Remark string `json:"remark"`
}
