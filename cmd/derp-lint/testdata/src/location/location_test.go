package location

import "errors"

func helper() error {
	const location = "another.Package.Function"
	return errors.New(location)
}
