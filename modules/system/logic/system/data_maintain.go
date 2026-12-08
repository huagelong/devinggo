// Package system
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package system

import (
	"context"
	"sort"
	"strings"

	"devinggo/modules/system/logic/base"
	"devinggo/modules/system/model"
	"devinggo/modules/system/model/req"
	"devinggo/modules/system/model/res"
	"devinggo/modules/system/myerror"
	"devinggo/modules/system/pkg/utils"
	"devinggo/modules/system/pkg/utils/slice"
	"devinggo/modules/system/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type sDataMaintain struct {
	base.BaseService
}

func init() {
	service.RegisterDataMaintain(NewSystemDataMaintain())
}

func NewSystemDataMaintain() *sDataMaintain {
	return &sDataMaintain{}
}

func (s *sDataMaintain) GetPageListForSearch(ctx context.Context, req *model.PageListReq, in *req.DataMaintainSearch) (rs []*res.DataMaintain, total int, err error) {
	allList, err := s.GetAllTableStatus(ctx, in.GroupName)
	if utils.IsError(err) {
		return
	}

	if g.IsEmpty(allList) {
		return
	}
	if !g.IsEmpty(in.Name) {
		allListNew := make([]*res.DataMaintain, 0)
		for _, v := range allList {
			if strings.Contains(v.Name, in.Name) {
				allListNew = append(allListNew, v)
			}
		}
		allList = allListNew
	}

	rs, err = slice.Paginate[*res.DataMaintain](allList, req.PageSize, req.Page)
	if utils.IsError(err) {
		return
	}
	total = len(allList)
	return
}

func (s *sDataMaintain) GetColumnList(ctx context.Context, source, tableName string) (rs map[string]*gdb.TableField, err error) {
	if g.IsEmpty(source) {
		source = "default"
	}
	db, err := gdb.Instance(source)
	if err != nil {
		return nil, myerror.ValidationFailed(ctx, "数据库组不存在")
	}
	rs, err = db.TableFields(ctx, tableName)
	if utils.IsError(err) {
		return
	}
	return
}

func (s *sDataMaintain) GetColumnDetailList(ctx context.Context, source string, tableName string) (rs []res.DataMaintainColumn, err error) {
	fields, err := s.GetColumnList(ctx, source, tableName)
	if utils.IsError(err) {
		return
	}
	rs = buildColumnDetailsFromFields(fields)
	return
}

func (s *sDataMaintain) GetAllTableStatus(ctx context.Context, groupName string) (rs []*res.DataMaintain, err error) {
	if g.IsEmpty(groupName) {
		groupName = "default"
	}
	db, configErr := gdb.Instance(groupName)
	if configErr != nil {
		err = myerror.ValidationFailed(ctx, "数据库组不存在")
		return
	}
	if db.GetConfig().Type == "sqlite" {
		tables, err := db.Tables(ctx)
		if err != nil {
			return nil, err
		}
		sort.Strings(tables)
		for _, table := range tables {
			rs = append(rs, &res.DataMaintain{Name: table, Engine: "SQLite"})
		}
		return rs, nil
	}

	if db.GetConfig().Type == "mysql" {
		rows, err := db.GetAll(ctx, "SELECT TABLE_NAME AS Name, TABLE_ROWS AS `Rows`, DATA_LENGTH AS Data_length, TABLE_COMMENT AS Comment, UPDATE_TIME AS Update_time, ENGINE AS Engine, TABLE_COLLATION AS Collation FROM information_schema.tables WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME")
		if err != nil {
			return nil, err
		}
		err = gconv.Structs(rows, &rs)
		return rs, err
	}
	rs, err = s.getPgsqlAllTableStatus(ctx, db)
	if utils.IsError(err) {
		return
	}
	return
}

func (s *sDataMaintain) getPgsqlAllTableStatus(ctx context.Context, db gdb.DB) (rs []*res.DataMaintain, err error) {
	query := `
		SELECT
			tc.table_name as "Name",
			COALESCE(st.n_live_tup, 0)::bigint as "Rows",
			pg_total_relation_size(format('%I.%I', tc.table_schema, tc.table_name)) as "Data_length",
			obj_description(format('%I.%I', tc.table_schema, tc.table_name)::regclass::oid, 'pg_class') as "Comment",
			CASE
				WHEN greatest(
					COALESCE(st.last_vacuum, '1970-01-01'::timestamp),
					COALESCE(st.last_autovacuum, '1970-01-01'::timestamp)
				) = '1970-01-01'::timestamp THEN ''
				ELSE to_char(greatest(
					COALESCE(st.last_vacuum, '1970-01-01'::timestamp),
					COALESCE(st.last_autovacuum, '1970-01-01'::timestamp)
				), 'YYYY-MM-DD HH24:MI:SS')
			END as "Update_time",
			'PostgreSQL' as "Engine",
			'UTF8' as "Collation"
		FROM
			information_schema.tables tc
			LEFT JOIN pg_stat_user_tables st ON tc.table_name = st.relname AND tc.table_schema = st.schemaname
		WHERE
			tc.table_schema = current_schema()
			AND tc.table_type = 'BASE TABLE'
		ORDER BY
			tc.table_name`

	tablesInfo, err := db.GetAll(ctx, query)
	if utils.IsError(err) {
		return
	}

	err = gconv.Structs(tablesInfo, &rs)
	if utils.IsError(err) {
		return
	}
	return
}

func buildColumnDetailsFromFields(fields map[string]*gdb.TableField) []res.DataMaintainColumn {
	if len(fields) == 0 {
		return make([]res.DataMaintainColumn, 0)
	}

	fieldList := make([]*gdb.TableField, 0, len(fields))
	for _, field := range fields {
		fieldList = append(fieldList, field)
	}
	sort.Slice(fieldList, func(i, j int) bool {
		return fieldList[i].Index < fieldList[j].Index
	})

	details := make([]res.DataMaintainColumn, 0, len(fieldList))
	for _, field := range fieldList {
		details = append(details, res.DataMaintainColumn{
			Field:        field.Name,
			Type:         field.Type,
			Nullable:     field.Null,
			Key:          field.Key,
			DefaultValue: gconv.String(field.Default),
			Comment:      field.Comment,
		})
	}
	return details
}
