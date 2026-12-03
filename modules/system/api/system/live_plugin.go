package system

import (
	"devinggo/modules/system/model"
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type DeployPluginReq struct {
	g.Meta `path:"/livePlugin/deploy" method:"post" mime:"multipart/form-data" tags:"modules" x-permission:"system:systemModules:deploy" x-exceptAccessLog:"true"`
	model.AuthorHeader
	File *ghttp.UploadFile `json:"file" type:"file" v:"required"`
}
type PluginListReq struct {
	g.Meta `path:"/livePlugin/list" method:"get" tags:"modules" x-permission:"system:systemModules:deploy"`
	model.AuthorHeader
}
type DeletePluginReq struct {
	g.Meta `path:"/livePlugin/delete" method:"post" tags:"modules" x-permission:"system:systemModules:deploy"`
	model.AuthorHeader
	ID           string `json:"id" v:"required"`
	Installation int64  `json:"installation" v:"min:1"`
	Version      int    `json:"version" v:"min:1"`
}
type EnablePluginReq struct {
	g.Meta `path:"/livePlugin/status" method:"post" tags:"modules" x-permission:"system:systemModules:deploy"`
	model.AuthorHeader
	ID      string `json:"id" v:"required"`
	Enabled *bool  `json:"enabled" v:"required"`
}

// Page and call permissions depend on the requested plugin and are verified by the controller.
type PluginPageReq struct {
	g.Meta `path:"/livePlugin/page" method:"get" tags:"modules" x-exceptAuth:"true"`
	model.AuthorHeader
	ID string `json:"id" v:"required"`
}
type PluginCallReq struct {
	g.Meta `path:"/livePlugin/call" method:"post" tags:"modules" x-exceptAuth:"true" x-exceptAccessLog:"true"`
	model.AuthorHeader
	ID      string          `json:"id" v:"required"`
	Version int             `json:"version" v:"min:1"`
	Action  string          `json:"action" v:"in:read,write"`
	Input   json.RawMessage `json:"input"`
}
type PluginOK struct{}
type PluginListRes struct {
	Items []g.Map `json:"items"`
}
type PluginPageRes struct {
	Title   string `json:"title"`
	Version int    `json:"version"`
	HTML    string `json:"html"`
}
type PluginCallRes struct {
	Result json.RawMessage `json:"result"`
}
