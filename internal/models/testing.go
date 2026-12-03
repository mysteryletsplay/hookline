package models

// UpdateCampaignForTesting sets columns of a campaign directly, for tests
// of other packages that need a campaign in a state the API would not
// produce (e.g. one launched long ago).
func UpdateCampaignForTesting(id int64, values map[string]interface{}) error {
	return db.Model(&Campaign{}).Where("id = ?", id).Updates(values).Error
}
