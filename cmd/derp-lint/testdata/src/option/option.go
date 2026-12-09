package option

import (
	"github.com/benpate/derp"
	. "github.com/benpate/derp"
)

func called() error {
	return derp.Internal("option.called", "message", derp.WithNotFound(), derp.WithCode(404), (derp.WithNotFound)(), WithNotFound())
}

func uncalled() error {
	return derp.Internal("option.uncalled", "message", derp.WithNotFound) // want `derp.WithNotFound is not called; write derp.WithNotFound\(\)`
}

func uncalledWithArgument() error {
	return derp.Internal("option.uncalledWithArgument", "message", derp.WithCode) // want `derp.WithCode is not called, so it sets nothing; write derp.WithCode\(...\)`
}

func uncalledParenthesized() error {
	return derp.Internal("option.uncalledParenthesized", "message", (derp.WithNotFound)) // want `derp.WithNotFound is not called`
}

func uncalledDotImport() error {
	return Internal("option.uncalledDotImport", "message", WithNotFound) // want `derp.WithNotFound is not called`
}

func assigned() derp.Option {
	option := derp.WithNotFound // want `derp.WithNotFound is not called`
	return option()
}

func local() derp.Option { return nil }

func notDerp() any {
	_ = derp.Message
	_ = derp.Internal
	return local
}
