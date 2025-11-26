package service

import (
	"fmt"
	"github.com/redis/go-redis/v9"
	"go-admin/common/service"

	"go-admin/app/web/models"
	"go-admin/app/web/service/dto"
	cDto "go-admin/common/dto"
)

type Banner struct {
	service.Service
}

// GetPage 获取Banner列表
func (e *Banner) GetPage(c *dto.BannerGetPageReq, list *[]models.BannerApi, count *int64) error {
	model := models.Banner{}
	err := e.Orm.Model(&model).
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
		).Order("id desc").
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
	e.Cache.Set("aaaaaaaaaaa", 123, 0)
	http := "http"
	if e.Context.Request.TLS != nil {
		http = "https"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       2,  // use default DB
	})

	err = rdb.Set(e.Context, "aaaaaaaaaaa", "132132", 0).Err()
	if err != nil {
		panic(err)
	}
	val, err := rdb.Get(e.Context, "aaaaaaaaaaa").Result()
	if err != nil {
		panic(err)
	}

	fmt.Printf("aa:%v\n", val)
	for key, value := range *list {
		(*list)[key].BannerImage = http + "://" + e.Context.Request.Host + value.BannerImage
	}
	if err != nil {
		e.Log.Errorf("Service GetSysConfigPage error:%s", err)
		return err
	}
	return nil
}
