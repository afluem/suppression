package suppression

import "errors"

// Errors returned by the package. Test for them with errors.Is; messages
// never contain a recipient address.
var (
	// ErrInvalidConfig: New was given an unusable Config.
	ErrInvalidConfig = errors.New("suppression: invalid configuration")

	// ErrInvalidAddress: the recipient is not an address Normalize accepts.
	ErrInvalidAddress = errors.New("suppression: invalid address")

	// ErrInvalidScope: the tenant or topic is empty, too long, contains a
	// control character, or uses a reserved value where it is not allowed.
	ErrInvalidScope = errors.New("suppression: invalid scope")

	// ErrInvalidRecord: a record has an unknown reason, inconsistent
	// times or an invalid source, or a record returned by the Store does
	// not satisfy the Store contract.
	ErrInvalidRecord = errors.New("suppression: invalid record")

	// ErrNotFound: no record has the key. Stores return it from Get.
	ErrNotFound = errors.New("suppression: record not found")

	// ErrConflict: the stored version changed between read and write.
	// Stores return it from Put; the List returns it after three retries.
	ErrConflict = errors.New("suppression: concurrent update")

	// ErrStore wraps any other error returned by the Store, which stays
	// available to errors.Is and errors.As.
	ErrStore = errors.New("suppression: store failed")
)
