package models

import (
	"go-admin/common/models"
)

type Banner struct {
	models.Model
}

type BannerField struct {
	models.Model
	BannerName  string `json:"banner_name" gorm:"size:255;comment:banner_name"`   //
	BannerImage string `json:"banner_image" gorm:"size:255;comment:banner_image"` //
	Sort        int    `json:"sort" gorm:"size:11;comment:sort"`                  //
	Status      int    `json:"status" gorm:"size:1;comment:status"`               //
	TurnType    int    `json:"turn_type" gorm:"size:1;comment:turn_type"`         //
	Link        string `json:"link" gorm:"size:255;comment:link"`                 //
	ArticleId   int    `json:"article_id" gorm:"size:11;comment:article_id"`      //
	models.BaseTime
}

type BannerApi struct {
	models.Model
	BannerImage string `json:"banner_image" gorm:"size:255;comment:banner_image"` //
	TurnType    int    `json:"turn_type" gorm:"size:1;comment:turn_type"`         //
	Link        string `json:"link" gorm:"size:255;comment:link"`                 //
	ArticleId   int    `json:"article_id" gorm:"size:11;comment:article_id"`      //
}

func (*Banner) TableName() string {
	return "mk_info_banner"
}

func (e *Banner) GetId() interface{} {
	return e.Id
}
