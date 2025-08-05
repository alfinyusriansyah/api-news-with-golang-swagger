package model

type MediaList struct {
	ID                            int     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RevisedMediaList              string  `gorm:"column:revised_media_list" json:"revised_media_list"`
	CirculationUpdate2025         float64 `gorm:"column:circulation_update_2025" json:"circulation_update_2025"`
	Impression                    float64 `gorm:"column:impression" json:"impression"`
	TierMediaBasedOnRelevance2025 string  `gorm:"column:tier_media_based_on_relevance_2025" json:"tier_media_based_on_relevance_2025"`
	MediaTierBasedOnFormula2025   string  `gorm:"column:media_tier_based_on_formula_2025" json:"media_tier_based_on_formula_2025"`
	MediaType                     string  `gorm:"column:media_type" json:"media_type"`
	Market                        string  `gorm:"column:market" json:"market"`
}

// ✅ force GORM to use correct table name
func (MediaList) TableName() string {
	return "media_list"
}
