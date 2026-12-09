package repositories

import "errors"

// ErrNotFound is returned by repository lookups, updates and deletes when no
// row matches the given key.
var ErrNotFound = errors.New("repository: record not found")

var ErrMessageCursorNotFound = errors.New("message cursor not found")
