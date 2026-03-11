package models

import "gorm.io/gorm"

type Deployment struct {
	gorm.Model
	AppID      uint   `json:"app_id"`
	Status     string `json:"status"` // "building", "success", "failed"
	BuildLog   string `gorm:"type:text" json:"build_log"`
	CommitHash string `json:"commit_hash"`
	ImageTag   string `json:"image_tag"`
	Duration   int64  `json:"duration"`
}
