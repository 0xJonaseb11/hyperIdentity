package handler

import "errors"

var errMissingID = errors.New("id is required")

var errDocumentTooLarge = errors.New("document exceeds maximum size")
