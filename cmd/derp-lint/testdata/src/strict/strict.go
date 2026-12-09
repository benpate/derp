package strict

import "errors"

type Widget struct{}

func (w Widget) Good() error {
	const location = "strict.Widget.Good"
	return errors.New(location)
}

func (w Widget) Prefixed() error {
	const location = "module.strict.Widget.Prefixed" // want `want "strict.Widget.Prefixed"`
	return errors.New(location)
}

func (w Widget) ReceiverOmitted() error {
	const location = "strict.ReceiverOmitted" // want `want "strict.Widget.ReceiverOmitted"`
	return errors.New(location)
}

func plain() error {
	const location = "plain" // want `want "strict.plain"`
	return errors.New(location)
}
