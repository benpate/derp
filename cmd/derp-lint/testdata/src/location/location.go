package location

import "errors"

type Widget struct{}

type Other struct{}

type Box[T any] struct{}

type location2 struct{}

func plain() error {
	const location = "location.plain"
	return errors.New(location)
}

func bare() error {
	const location = "bare"
	return errors.New(location)
}

func modulePrefix() error {
	const location = "module.location.modulePrefix"
	return errors.New(location)
}

func underscore() error {
	const location = "handler.location_underscore"
	return errors.New(location)
}

func wrongFunction() error {
	const location = "location.somethingElse" // want `location "location.somethingElse" does not name its function; want "location.wrongFunction"`
	return errors.New(location)
}

func wrongBare() error {
	const location = "somethingElse" // want `want "wrongBare"`
	return errors.New(location)
}

func claimsReceiver() error {
	const location = "location.Widget.claimsReceiver" // want `want "location.claimsReceiver"`
	return errors.New(location)
}

func (w Widget) Good() error {
	const location = "location.Widget.Good"
	return errors.New(location)
}

func (w *Widget) ReceiverOmitted() error {
	const location = "location.ReceiverOmitted"
	return errors.New(location)
}

func (w *Widget) WrongFunction() error {
	const location = "location.Widget.Good" // want `want "location.Widget.WrongFunction"`
	return errors.New(location)
}

func (w *Widget) WrongReceiver() error {
	const location = "location.Other.WrongReceiver" // want `want "location.Widget.WrongReceiver"`
	return errors.New(location)
}

func (w *Widget) WrongCase() error {
	const location = "location.widget.WrongCase" // want `want "location.Widget.WrongCase"`
	return errors.New(location)
}

func (w *Widget) OmittedAndWrong() error {
	const location = "location.Good" // want `want "location.OmittedAndWrong"`
	return errors.New(location)
}

func (w *Widget) StopsAtReceiver() error {
	const location = "location.Widget" // want `want "location.Widget.StopsAtReceiver"`
	return errors.New(location)
}

func (b *Box[T]) Generic() error {
	const location = "location.Box.Other" // want `want "location.Box.Generic"`
	return errors.New(location)
}

func (l location2) Parenthesized() error {
	const location = "location.location2.Parenthesized"
	return errors.New(location)
}

func closure() func() error {
	return func() error {
		const location = "location.namedByTheClosure"
		return errors.New(location)
	}
}

func notChecked() error {
	const prefix = "location."
	const location = prefix + "anything"
	const other, location2 = "a", 1
	var location3 = "location.variable"
	type local struct{}
	const (
		count int = iota
	)
	return errors.New(location + other + location3)
}

func rawString() error {
	const location = `location.raw` // want `want "location.rawString"`
	return errors.New(location)
}

func declaredOnly() error

func blank() error {
	const location = "" // want `want "blank"`
	return errors.New(location)
}

type Inbox struct{}

func (i Inbox) Inbox() error {
	const location = "location.Other.Inbox" // want `want "location.Inbox.Inbox"`
	return errors.New(location)
}

type Outbox struct{}

func (o Outbox) Outbox() error {
	const location = "module.Outbox"
	return errors.New(location)
}
