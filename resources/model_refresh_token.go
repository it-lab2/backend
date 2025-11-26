/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type RefreshToken struct {
	Key
	Attributes RefreshTokenAttributes `json:"attributes"`
}
type RefreshTokenResponse struct {
	Data     RefreshToken `json:"data"`
	Included Included     `json:"included"`
}

type RefreshTokenListResponse struct {
	Data     []RefreshToken `json:"data"`
	Included Included       `json:"included"`
	Links    *Links         `json:"links"`
}

// MustRefreshToken - returns RefreshToken from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustRefreshToken(key Key) *RefreshToken {
	var refreshToken RefreshToken
	if c.tryFindEntry(key, &refreshToken) {
		return &refreshToken
	}
	return nil
}
