package jwt

import "go.uber.org/fx"

// Module provides the JWT service to the Fx dependency graph.
var Module = fx.Module("jwt",
	fx.Provide(
		NewService,
	),
)
