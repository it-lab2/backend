/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type RecoverPassword struct {
	Key
	Attributes RecoverPasswordAttributes `json:"attributes"`
}
type RecoverPasswordResponse struct {
	Data     RecoverPassword `json:"data"`
	Included Included        `json:"included"`
}

type RecoverPasswordListResponse struct {
	Data     []RecoverPassword `json:"data"`
	Included Included          `json:"included"`
	Links    *Links            `json:"links"`
}

// MustRecoverPassword - returns RecoverPassword from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustRecoverPassword(key Key) *RecoverPassword {
	var recoverPassword RecoverPassword
	if c.tryFindEntry(key, &recoverPassword) {
		return &recoverPassword
	}
	return nil
}
