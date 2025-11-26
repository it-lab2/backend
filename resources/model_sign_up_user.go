/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type SignUpUser struct {
	Key
	Attributes SignUpUserAttributes `json:"attributes"`
}
type SignUpUserResponse struct {
	Data     SignUpUser `json:"data"`
	Included Included   `json:"included"`
}

type SignUpUserListResponse struct {
	Data     []SignUpUser `json:"data"`
	Included Included     `json:"included"`
	Links    *Links       `json:"links"`
}

// MustSignUpUser - returns SignUpUser from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustSignUpUser(key Key) *SignUpUser {
	var signUpUser SignUpUser
	if c.tryFindEntry(key, &signUpUser) {
		return &signUpUser
	}
	return nil
}
