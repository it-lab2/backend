/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type OAuth2Callback struct {
	Key
	Attributes OAuth2CallbackAttributes `json:"attributes"`
}
type OAuth2CallbackResponse struct {
	Data     OAuth2Callback `json:"data"`
	Included Included       `json:"included"`
}

type OAuth2CallbackListResponse struct {
	Data     []OAuth2Callback `json:"data"`
	Included Included         `json:"included"`
	Links    *Links           `json:"links"`
}

// MustOAuth2Callback - returns OAuth2Callback from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustOAuth2Callback(key Key) *OAuth2Callback {
	var oAuth2Callback OAuth2Callback
	if c.tryFindEntry(key, &oAuth2Callback) {
		return &oAuth2Callback
	}
	return nil
}
