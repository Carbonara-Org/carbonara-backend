package docs

import _ "embed"

// PatchedSwagger holds the post-processed OpenAPI document (docs/swagger.json).
//
// Run `make swag` after editing handler annotations to regenerate swagger.json
// and re-apply response example post-processing via tools/swaggerpost.
// This file is hand-written and is NOT overwritten by `swag init`.
//
//go:embed swagger.json
var PatchedSwagger []byte
