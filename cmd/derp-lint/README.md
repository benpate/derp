# derp-lint

`derp-lint` reports two mistakes in code that calls [derp](../../README.md) which the compiler accepts. It is a module of its own, so that derp does not depend on `golang.org/x/tools`.

```sh
go install github.com/benpate/derp/cmd/derp-lint@latest
derp-lint ./...
derp-lint -fix ./...
```

## derplocation

A function names itself in a `const location`, and that string is typed by hand. This check reports a constant that names a different function or receiver than the one that contains it, and `-fix` rewrites the string.

```go
func (service *Attachment) DeleteByCriteria() error {
	const location = "service.Attachment.DeleteByStream" // reported; want "service.Attachment.DeleteByCriteria"
```

The check corrects only the parts it can verify, and keeps the rest of the string:

- **The last segment is the function's name.** `handler.mastodon_GetStatus` is also accepted for a function named `GetStatus`.
- **The segment before it is the receiver, when one is written.** A segment counts as a receiver when it names a type in the package, or differs from the receiver only by case. A location that leaves the receiver out, such as `sender.Send` for `Sender.Send`, is accepted.
- **Anything earlier is not checked.** A module prefix such as `hannibal.sender.Send` is accepted.

Three places are skipped: a constant declared inside a function literal, which has no name to compare with; a constant that is not a plain string literal; and every `_test.go` file.

Pass `-derplocation.strict` to require the whole string to be `package.Receiver.Function`.

## derpoption

Options travel in derp's `details ...any`, so the compiler cannot check them. This check reports an option function that is used without being called.

```go
derp.Internal(location, "message", derp.WithNotFound) // reported; -fix adds the parentheses
derp.Internal(location, "message", derp.WithCode)     // reported; no fix, because the argument is unknown
```

derp applies an option that takes no argument even when it is written this way. An option that takes an argument, such as `derp.WithCode`, cannot be applied and is stored as a detail.
