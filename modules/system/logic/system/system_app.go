// Package system
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/master/LICENSE

package system

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"
	"time"

	"devinggo/internal/dao"
	"devinggo/internal/model/do"
	"devinggo/internal/model/entity"
	"devinggo/modules/system/consts"
	"devinggo/modules/system/logic/base"
	"devinggo/modules/system/model"
	"devinggo/modules/system/model/req"
	"devinggo/modules/system/model/res"
	"devinggo/modules/system/myerror"
	"devinggo/modules/system/pkg/cache"
	"devinggo/modules/system/pkg/contexts"
	"devinggo/modules/system/pkg/hook"
	"devinggo/modules/system/pkg/orm"
	"devinggo/modules/system/pkg/utils"
	"devinggo/modules/system/pkg/utils/request"
	"devinggo/modules/system/service"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSystemApp struct {
	base.BaseService
}

func init() {
	service.RegisterSystemApp(NewSystemApp())
}

func NewSystemApp() *sSystemApp {
	return &sSystemApp{}
}

func (s *sSystemApp) Model(ctx context.Context) *gdb.Model {
	return dao.SystemApp.Ctx(ctx).Hook(hook.Default()).Cache(orm.SetCacheOption(ctx)).OnConflict("id")
}

func (s *sSystemApp) GetAppId(ctx context.Context) (string, error) {
	randomBytes := make([]byte, 5)
	_, err := rand.Read(randomBytes)
	if utils.IsError(err) {
		return "", err
	}
	return hex.EncodeToString(randomBytes), nil
}

func (s *sSystemApp) GetAppKey(ctx context.Context) (string, error) {
	randomBytes := make([]byte, 8)
	_, err := rand.Read(randomBytes)
	if utils.IsError(err) {
		return "", err
	}
	return hex.EncodeToString(randomBytes), nil
}

func (s *sSystemApp) GetAppSecret(ctx context.Context) (string, error) {
	// 生成32个字节的随机数
	randomBytes := make([]byte, 32)
	_, err := rand.Read(randomBytes)
	if utils.IsError(err) {
		return "", err
	}
	// 将随机字节转换为十六进制字符串
	hexStr := hex.EncodeToString(randomBytes)

	// 将十六进制字符串编码为base64
	base64Str := base64.StdEncoding.EncodeToString([]byte(hexStr))

	return base64Str, nil
}

func (s *sSystemApp) BindApp(ctx context.Context, Id int64, ApiIds []int64) (err error) {
	_, err = service.SystemAppApi().Model(ctx).Where("app_id", Id).Delete()
	if utils.IsError(err) {
		return err
	}
	for _, apiId := range ApiIds {
		_, err = service.SystemAppApi().Model(ctx).Insert(g.Map{
			"app_id": Id,
			"api_id": apiId,
		})
		if utils.IsError(err) {
			return err
		}
	}
	return
}

func (s *sSystemApp) GetPageListForSearch(ctx context.Context, req *model.PageListReq, in *req.SystemAppSearch) (rs []*res.SystemApp, total int, err error) {
	m, err := s.handleSearch(ctx, in)
	if err != nil {
		return
	}
	var appList []*entity.SystemApp
	err = orm.NewQuery(m).WithPageListReq(req).ScanAndCount(&appList, &total)
	if utils.IsError(err) {
		return nil, 0, err
	}
	rs = make([]*res.SystemApp, 0)
	if !g.IsEmpty(appList) {
		if err = gconv.Structs(appList, &rs); utils.IsError(err) {
			return nil, 0, err
		}
		// 获取分组名称
		groupIds := make([]int64, 0)
		for _, item := range rs {
			if item.GroupId > 0 {
				groupIds = append(groupIds, item.GroupId)
			}
		}
		if len(groupIds) > 0 {
			var groups []*entity.SystemAppGroup
			err = service.SystemAppGroup().Model(ctx).WhereIn("id", groupIds).Scan(&groups)
			if !utils.IsError(err) && !g.IsEmpty(groups) {
				groupMap := make(map[int64]string)
				for _, group := range groups {
					groupMap[group.Id] = group.Name
				}
				for _, item := range rs {
					if name, ok := groupMap[item.GroupId]; ok {
						item.GroupName = name
					}
				}
			}
		}
	}
	return
}

func (s *sSystemApp) GetApiList(ctx context.Context, id int64) (out []int64, err error) {
	result, err := service.SystemAppApi().Model(ctx).Fields("api_id").Where("app_id", id).Array()
	if utils.IsError(err) {
		return nil, err
	}
	if !g.IsEmpty(result) {
		out = gconv.SliceInt64(result)
	}
	return
}

func (s *sSystemApp) handleSearch(ctx context.Context, in *req.SystemAppSearch) (*gdb.Model, error) {
	m := s.Model(ctx)
	if !g.IsEmpty(in.AppName) {
		m = m.Where("app_name", in.AppName)
	}

	if !g.IsEmpty(in.AppId) {
		m = m.Where("app_id", in.AppId)
	}

	if !g.IsEmpty(in.GroupId) {
		m = m.Where("group_id", in.GroupId)
	}

	if !g.IsEmpty(in.Status) {
		m = m.Where("status", in.Status)
	}
	return whereDateRange(m, "created_at", in.CreatedAt)
}

func (s *sSystemApp) Save(ctx context.Context, in *req.SystemAppSave, userId int64) (id int64, err error) {
	saveData := do.SystemApp{
		GroupId:     in.GroupId,
		AppSecret:   in.AppSecret,
		AppName:     in.AppName,
		Status:      in.Status,
		AppId:       in.AppId,
		AppKey:      in.AppKey,
		Description: in.Description,
		Remark:      in.Remark,
	}
	rs, err := s.Model(ctx).Data(saveData).Insert()
	if utils.IsError(err) {
		return
	}
	tmpId, err := rs.LastInsertId()
	if utils.IsError(err) {
		return
	}
	id = gconv.Int64(tmpId)
	return
}

func (s *sSystemApp) GetById(ctx context.Context, id int64) (res *res.SystemApp, err error) {
	err = s.Model(ctx).Where("id", id).Scan(&res)
	if utils.IsError(err) {
		return
	}
	return
}

func (s *sSystemApp) Update(ctx context.Context, in *req.SystemAppUpdate) (err error) {
	updateData := do.SystemApp{
		GroupId:     in.GroupId,
		AppSecret:   in.AppSecret,
		AppName:     in.AppName,
		Status:      in.Status,
		AppId:       in.AppId,
		AppKey:      in.AppKey,
		Description: in.Description,
		Remark:      in.Remark,
	}
	_, err = s.Model(ctx).Data(updateData).Where("id", in.Id).Update()
	if utils.IsError(err) {
		return
	}
	return
}

func (s *sSystemApp) Delete(ctx context.Context, ids []int64) (err error) {
	_, err = s.Model(ctx).WhereIn("id", ids).Delete()
	if utils.IsError(err) {
		return err
	}
	return
}

func (s *sSystemApp) RealDelete(ctx context.Context, ids []int64) (err error) {
	var res []*res.SystemApp
	err = s.Model(ctx).Unscoped().WhereIn("id", ids).Scan(&res)
	if utils.IsError(err) {
		return
	}
	return
}

func (s *sSystemApp) Recovery(ctx context.Context, ids []int64) (err error) {
	_, err = s.Model(ctx).Unscoped().WhereIn("id", ids).Update(g.Map{"deleted_at": nil})
	if utils.IsError(err) {
		return err
	}
	return
}

func (s *sSystemApp) ChangeStatus(ctx context.Context, id int64, status int) (err error) {
	_, err = s.Model(ctx).Data(g.Map{"status": status}).Where("id", id).Update()
	if utils.IsError(err) {
		return err
	}
	return
}

func (s *sSystemApp) Verify(r *ghttp.Request) (bool, error) {
	ctx := r.Context()
	permission := contexts.GetPermission(ctx)
	if g.IsEmpty(permission) {
		return false, myerror.ValidationFailed(ctx, "权限标识未定义")
	}

	var api *entity.SystemApi
	err := service.SystemApi().Model(ctx).Where("access_name", permission).Scan(&api)
	if utils.IsError(err) {
		return false, err
	}
	authMode := api.AuthMode
	if authMode == 1 { //简易模式   HMAC（Hash-based Message Authentication Code）签名 + 时间戳防重放攻击
		appId := contexts.GetAppId(ctx)
		check, err := s.VerifyEasyMode(ctx, appId, api.Id)
		if utils.IsError(err) {
			return false, err
		}
		if !check {
			return false, myerror.ValidationFailed(ctx, "接口鉴权失败")
		}
		return true, nil
	} else if authMode == 2 { //复杂模式
		token := service.Token().GetAuthorization(r)
		if g.IsEmpty(token) {
			return false, myerror.MissingParameter(ctx, "参数不存在: Authorization token")
		}
		check, err := s.verifyNormalMode(ctx, token, api.Id)
		if utils.IsError(err) {
			return false, err
		}
		if !check {
			return false, myerror.ValidationFailed(ctx, "接口鉴权失败")
		}
		return true, nil
	} else {
		return false, myerror.ValidationFailed(ctx, "接口鉴权失败")
	}
}

// getAccessToken 获取access_token
func (s *sSystemApp) GetAccessToken(ctx context.Context) (token string, exp int64, err error) {
	appId := contexts.GetAppId(ctx)
	var app *entity.SystemApp
	err = s.Model(ctx).Where("app_id", appId).Scan(&app)
	if utils.IsError(err) {
		return
	}

	if g.IsEmpty(app) {
		err = myerror.ValidationFailed(ctx, "应用不存在")
		return
	}

	check, err := s.VerifyEasyMode(ctx, appId, 0)
	if utils.IsError(err) {
		err = myerror.ValidationFailed(ctx, err.Error())
		return
	}
	if !check {
		err = myerror.ValidationFailed(ctx, "接口鉴权失败")
		return
	}
	params := make(map[string]interface{})
	params["app_id"] = appId
	scene := consts.ApiScene + "_" + appId
	token, exp, err = service.Token().GetToken(ctx, scene, params)
	return
}

// getSignature 获取签名
func (s *sSystemApp) GetSignature(appSecret string, params map[string]interface{}) string {
	// 删除签名参数
	delete(params, "signature")
	// 准备数据
	data := url.Values{}
	data.Set("app_secret", appSecret)

	for key, value := range params {
		data.Set(key, gconv.String(value))
	}
	// 对数据进行排序
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return strings.Compare(keys[i], keys[j]) == -1 // 降序排序
	})
	var sortedData strings.Builder
	for _, k := range keys {
		if sortedData.Len() > 0 {
			sortedData.WriteString("&")
		}
		sortedData.WriteString(url.QueryEscape(k))
		sortedData.WriteString("=")
		sortedData.WriteString(url.QueryEscape(data.Get(k)))
	}
	hash, _ := gmd5.EncryptString(sortedData.String())
	return hash
}

func (s *sSystemApp) checkAppHasBindApi(ctx context.Context, appId, apiId int64) (bool, error) {
	count, err := service.SystemAppApi().Model(ctx).Where("app_id", appId).Where("api_id", apiId).Count()
	if utils.IsError(err) {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	return false, nil
}

// 复杂模式
func (s *sSystemApp) verifyNormalMode(ctx context.Context, token string, apiId int64) (check bool, err error) {
	identity, err := service.Token().ParseToken(ctx, token)
	if utils.IsError(err) {
		return false, err
	}

	if g.IsEmpty(identity) {
		return false, myerror.ValidationFailed(ctx, "接口鉴权失败")
	}

	scene := identity.Scene
	data := identity.Data
	appIdTmp, ok := data["app_id"]
	if !ok || g.IsEmpty(appIdTmp) {
		return false, myerror.ValidationFailed(ctx, "接口鉴权失败")
	}
	appId := gconv.String(appIdTmp)
	newScene := consts.ApiScene + "_" + appId
	if scene != newScene {
		return false, myerror.ValidationFailed(ctx, "接口鉴权失败")
	}

	check, _, err = s.VerifyPre(ctx, appId, apiId)
	if utils.IsError(err) {
		return false, err
	}

	if !check {
		err = myerror.ValidationFailed(ctx, "接口鉴权失败")
		return false, err
	}

	return true, nil
}

func (s *sSystemApp) VerifyPre(ctx context.Context, appId string, apiId int64) (check bool, app *entity.SystemApp, err error) {
	err = s.Model(ctx).Where("app_id", appId).Scan(&app)
	if utils.IsError(err) {
		return false, app, err
	}

	if g.IsEmpty(app) {
		err = myerror.ValidationFailed(ctx, "应用不存在")
		return false, app, err
	}

	if app.Status != 1 {
		err = myerror.ValidationFailed(ctx, "应用未激活")
		return false, app, err
	}

	if apiId == 0 {
		return true, app, nil
	}

	check, err = s.checkAppHasBindApi(ctx, app.Id, apiId)
	if utils.IsError(err) {
		err = myerror.ValidationFailed(ctx, "接口未绑定")
		return false, app, err
	}

	if !check {
		err = myerror.ValidationFailed(ctx, "接口鉴权失败")
		return false, app, err
	}
	return true, app, nil
}

// 简单模式
func (s *sSystemApp) VerifyEasyMode(ctx context.Context, appId string, apiId int64) (check bool, err error) {
	r := request.GetHttpRequest(ctx)
	if g.IsNil(r) {
		err = myerror.ValidationFailed(ctx, "上下文错误")
		return false, err
	}

	signatureRs := r.Get("signature")
	if g.IsEmpty(signatureRs) {
		return false, myerror.MissingParameter(ctx, "参数不存在: signature")
	}
	timestamp := r.Get("timestamp")
	if g.IsEmpty(timestamp) {
		return false, myerror.MissingParameter(ctx, "参数不存在: timestamp")
	}
	nonceRes := r.Get("nonce")
	if g.IsEmpty(nonceRes) {
		return false, myerror.MissingParameter(ctx, "参数不存在: nonce")
	}
	signature := signatureRs.String()
	nonce := nonceRes.String()

	timestampInt := gconv.Int64(timestamp)
	timestampStr := gconv.String(timestampInt)
	redisKey := "signCheck:" + appId + ":" + nonce
	diffTime := 60
	nowDiff := gconv.Int(gtime.Timestamp() - timestampInt)
	if nowDiff > diffTime {
		return false, myerror.ValidationFailed(ctx, "请求已过期")
	}
	result, err := cache.SetIfNotExist(ctx, redisKey, 1, gconv.Duration(diffTime)*time.Second)
	if utils.IsError(err) {
		g.Log().Error(ctx, "err:", err)
		return false, myerror.ValidationFailed(ctx, err.Error())
	}
	//g.Log().Info(ctx, "result:", result)
	if !result {
		return false, myerror.ValidationFailed(ctx, "重复请求")
	}

	check, app, err := s.VerifyPre(ctx, appId, apiId)
	if utils.IsError(err) {
		return false, err
	}

	if !check {
		err = myerror.ValidationFailed(ctx, "接口鉴权失败")
		return false, err
	}
	md5Str, err := gmd5.EncryptString(app.AppSecret + timestampStr + nonce)
	if utils.IsError(err) {
		err = myerror.ValidationFailed(ctx, "接口鉴权失败")
		return false, err
	}
	g.Log().Info(ctx, "md5Str:", md5Str)
	if signature != md5Str {
		err = myerror.ValidationFailed(ctx, "接口鉴权失败")
		return false, err
	}

	return true, nil
}
