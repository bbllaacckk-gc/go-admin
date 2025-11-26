package apis

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go-admin/app/web/models"
	"go-admin/app/web/service"
	"go-admin/app/web/service/dto"
	"go-admin/common/apis"
)

type Home struct {
	apis.Api
}

// GetBanner 获取文章列表
func (e Home) GetBanner(c *gin.Context) {
	s := service.Banner{}
	req := dto.BannerGetPageReq{}

	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.Form).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		return
	}
	
	fmt.Printf("%+v\n", req)
	list := make([]models.BannerApi, 0)
	var count int64
	err = s.GetPage(&req, &list, &count)
	if err != nil {
		e.Error(500, err, "查询失败")
		return
	}
	e.OK1000(list, "success")
	//e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")  //分页

}
