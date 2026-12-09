package derp

import (
	"sync"
	"sync/atomic"
)

// Reporter sends an error to an outside destination, such as a log or a database.
// It handles its own failures: derp.Report recovers and discards a panic, and reports nothing about it.
type Reporter interface {

	// Report records one error.  It runs on the goroutine that called derp.Report, and from many
	// goroutines at once, so it must be safe for concurrent use and must return quickly.
	Report(error)
}

// reporterList is a concurrency-safe list of Reporters. Readers never lock, and every writer
// takes the lock and publishes a new list with one atomic store.
type reporterList struct {
	lock      sync.Mutex                 // serializes writers; readers never take it
	reporters atomic.Pointer[[]Reporter] // the current, immutable list
}

// Set replaces the entire list with the provided reporters in a single atomic swap.
// A nil reporter is left out of the list.
func (list *reporterList) Set(reporters ...Reporter) {

	if list == nil {
		return
	}

	// Cloned defensively: the caller may keep (and mutate) its own slice, and a published
	// list must never change underneath a concurrent Report.
	value := make([]Reporter, 0, len(reporters))

	for _, reporter := range reporters {
		if reporter != nil {
			value = append(value, reporter)
		}
	}

	// RULE: Every writer takes the lock, or this store can land inside an Add and be lost.
	list.lock.Lock()
	defer list.lock.Unlock()

	list.reporters.Store(&value)
}

// Add appends a new reporter to this list.  A nil reporter is not added.
func (list *reporterList) Add(reporter Reporter) {

	if (list == nil) || (reporter == nil) {
		return
	}

	// RULE: Copy-on-write under the writer lock.  Appending to the published slice in place
	// could grow a backing array while a concurrent Report is ranging it.
	list.lock.Lock()
	defer list.lock.Unlock()

	current := list.slice()

	value := make([]Reporter, len(current), len(current)+1)
	copy(value, current)
	value = append(value, reporter)

	list.reporters.Store(&value)
}

// Clear removes all reporters from this list.
func (list *reporterList) Clear() {

	if list == nil {
		return
	}

	list.lock.Lock()
	defer list.lock.Unlock()

	list.reporters.Store(&[]Reporter{})
}

// Len returns the number of reporters currently in this list.
func (list *reporterList) Len() int {
	return len(list.slice())
}

// slice returns the current, immutable list of reporters.  Callers may range it freely --
// it will never change -- but must NEVER write into it.
func (list *reporterList) slice() []Reporter {

	// A nil list is empty
	if list == nil {
		return []Reporter{}
	}

	if value := list.reporters.Load(); value != nil {
		return *value
	}

	// A zero-value reporterList is usable, and empty.  This returns an empty (not nil)
	// slice so that the return value is always safe to range, index-check, and re-slice.
	return []Reporter{}
}

// report sends the error to every reporter in this list.
func (list *reporterList) report(err error) {

	// The loaded list is immutable, so this range is safe against concurrent Set/Add/Clear.
	for _, reporter := range list.slice() {
		safeReport(reporter, err)
	}
}

// safeReport sends the error to one reporter, and recovers if that reporter panics,
// so that the caller keeps running and the remaining reporters still receive the error.
func safeReport(reporter Reporter, err error) {

	// The panic is discarded: Report returns nothing, and no other reporter can be trusted with it.
	defer func() {
		_ = recover()
	}()

	reporter.Report(err)
}
