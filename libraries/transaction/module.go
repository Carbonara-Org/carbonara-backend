package transaction

import "go.uber.org/fx"

var Module = fx.Module("transaction",
	fx.Provide(
		fx.Annotate(
			NewManager,
			fx.As(new(Manager)),
		),
	),
)
