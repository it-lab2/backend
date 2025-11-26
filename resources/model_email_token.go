/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type EmailToken struct {
	Key
	Attributes EmailTokenAttributes `json:"attributes"`
}
type EmailTokenResponse struct {
	Data     EmailToken `json:"data"`
	Included Included   `json:"included"`
}

type EmailTokenListResponse struct {
	Data     []EmailToken `json:"data"`
	Included Included     `json:"included"`
	Links    *Links       `json:"links"`
}

// MustEmailToken - returns EmailToken from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustEmailToken(key Key) *EmailToken {
	var emailToken EmailToken
	if c.tryFindEntry(key, &emailToken) {
		return &emailToken
	}
	return nil
}
