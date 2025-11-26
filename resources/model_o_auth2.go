/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type OAuth2 struct {
	Key
	Attributes OAuth2Attributes `json:"attributes"`
}
type OAuth2Response struct {
	Data     OAuth2   `json:"data"`
	Included Included `json:"included"`
}

type OAuth2ListResponse struct {
	Data     []OAuth2 `json:"data"`
	Included Included `json:"included"`
	Links    *Links   `json:"links"`
}

// MustOAuth2 - returns OAuth2 from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustOAuth2(key Key) *OAuth2 {
	var oAuth2 OAuth2
	if c.tryFindEntry(key, &oAuth2) {
		return &oAuth2
	}
	return nil
}
