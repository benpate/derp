package derp

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/benpate/derp/reporters"
	"github.com/stretchr/testify/assert"
)

// countingReporter records how many times Report is called, so tests can
// verify that registered reporters are actually invoked.
type countingReporter struct {
	count int
}

func (reporter *countingReporter) Report(error) {
	reporter.count++
}

func TestReporterList_Global(t *testing.T) {

	original := globalReporters.slice()
	t.Cleanup(func() { globalReporters.Set(original...) })

	// The list starts with a single item: reporters.JSON{}
	assert.Equal(t, 1, globalReporters.Len())

	// Test making the list empty
	globalReporters.Clear()
	assert.Equal(t, 0, globalReporters.Len())

	// Test adding items to the list
	globalReporters.Add(reporters.JSON{})
	globalReporters.Add(reporters.JSON{})
	globalReporters.Add(reporters.JSON{})
	assert.Equal(t, 3, globalReporters.Len())
}

// TestReporterList_Local verifies that Add/Clear mutate the receiver itself,
// not the package-global list (the bug this method signature fixed).
func TestReporterList_Local(t *testing.T) {

	globalLen := globalReporters.Len()

	// A zero-value reporterList is usable
	var list reporterList
	assert.Equal(t, 0, list.Len())

	// Add must grow the local list
	list.Add(reporters.JSON{})
	list.Add(reporters.JSON{})
	assert.Equal(t, 2, list.Len())

	// ...and must NOT touch the global list
	assert.Equal(t, globalLen, globalReporters.Len())

	// Clear must empty the local list, leaving the global untouched
	list.Clear()
	assert.Equal(t, 0, list.Len())
	assert.Equal(t, globalLen, globalReporters.Len())
}

// TestReporterList_Set verifies that Set replaces the whole list in one step, and that later
// changes to the caller's slice do not leak into the published list.
func TestReporterList_Set(t *testing.T) {

	var list reporterList

	first := &countingReporter{}
	second := &countingReporter{}

	// Set replaces whatever was there before
	list.Add(reporters.JSON{})
	list.Set(first, second)
	assert.Equal(t, 2, list.Len())

	// The published list is a defensive copy: mutating the caller's slice changes nothing
	values := []Reporter{first}
	list.Set(values...)
	values[0] = second
	assert.Equal(t, 1, list.Len())
	assert.Same(t, first, list.slice()[0])
}

// TestReporterList_Report verifies that every registered reporter is invoked
// once per call to Report, and that a nil error is never reported.
func TestReporterList_Report(t *testing.T) {

	original := globalReporters.slice()
	t.Cleanup(func() { globalReporters.Set(original...) })

	first := &countingReporter{}
	second := &countingReporter{}

	globalReporters.Clear()
	globalReporters.Add(first)
	globalReporters.Add(second)

	Report(NotFound("location", "message"))
	Report(NotFound("location", "message"))

	assert.Equal(t, 2, first.count)
	assert.Equal(t, 2, second.count)

	// A nil error must NOT be reported to any reporter
	Report(nil)
	assert.Equal(t, 2, first.count)
	assert.Equal(t, 2, second.count)
}

// TestReporterList_ConcurrentSetAndReport is the reason this type holds an atomic pointer: a
// server that reloads its logging configuration calls Set from a reload goroutine while every
// other goroutine in the process may be inside Report.  Run with -race.  Against the old bare
// slice this was undefined behavior -- a torn slice header mid-range; against the atomic swap
// every Report sees one complete generation.
func TestReporterList_ConcurrentSetAndReport(t *testing.T) {

	var list reporterList

	first := &atomicCountingReporter{}
	second := &atomicCountingReporter{}
	list.Set(first)

	var waitGroup sync.WaitGroup

	// The reloader: swap the whole list, repeatedly
	waitGroup.Add(1)

	go func() {
		defer waitGroup.Done()

		for index := 0; index < 1000; index++ {
			if index%2 == 0 {
				list.Set(first, second)
			} else {
				list.Set(second)
			}
		}
	}()

	// The reporters: what every other goroutine in a process does
	err := NotFound("location", "message")

	for worker := 0; worker < 8; worker++ {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			for index := 0; index < 1000; index++ {
				for _, reporter := range list.slice() {
					reporter.Report(err)
				}
			}
		}()
	}

	waitGroup.Wait()

	// Every Report reached SOME complete generation
	assert.Positive(t, first.count.Load()+second.count.Load())
}

// TestReporterList_ConcurrentAdds pins the copy-on-write in Add: concurrent Adds must not lose
// entries to a torn append.  Run with -race.
func TestReporterList_ConcurrentAdds(t *testing.T) {

	var list reporterList

	var waitGroup sync.WaitGroup

	for worker := 0; worker < 8; worker++ {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			for index := 0; index < 25; index++ {
				list.Add(&atomicCountingReporter{})
			}
		}()
	}

	waitGroup.Wait()

	assert.Equal(t, 200, list.Len(), "no Add may be lost")
}

// atomicCountingReporter counts reports without data races, so it can be shared across the
// goroutines of the concurrency tests above.
type atomicCountingReporter struct {
	count atomic.Int64
}

// Report counts one reported error.
func (reporter *atomicCountingReporter) Report(error) {
	reporter.count.Add(1)
}

// panickingReporter panics whenever it is asked to report an error.
type panickingReporter struct{}

func (panickingReporter) Report(error) {
	panic("reporter failed")
}

// TestSetReporters_Nil verifies that SetReporters(nil) leaves an empty list that Report can use.
func TestSetReporters_Nil(t *testing.T) {

	original := globalReporters.slice()
	t.Cleanup(func() { globalReporters.Set(original...) })

	SetReporters(nil)
	assert.Equal(t, 0, globalReporters.Len())
	assert.NotPanics(t, func() { Report(NotFound("location", "message")) })
}

// TestReporterList_NilReporter verifies that Set and Add leave nil reporters out of the list.
func TestReporterList_NilReporter(t *testing.T) {

	var list reporterList

	first := &countingReporter{}
	second := &countingReporter{}

	list.Set(first, nil, second)
	assert.Equal(t, 2, list.Len())
	assert.Same(t, first, list.slice()[0])
	assert.Same(t, second, list.slice()[1])

	list.Add(nil)
	assert.Equal(t, 2, list.Len())

	assert.NotPanics(t, func() { list.report(NotFound("location", "message")) })
	assert.Equal(t, 1, first.count)
	assert.Equal(t, 1, second.count)
}

// TestReporterList_TypedNilReporter verifies that a nil pointer inside a Reporter
// does not stop the reporters after it.
func TestReporterList_TypedNilReporter(t *testing.T) {

	var list reporterList
	var typedNil *countingReporter

	last := &countingReporter{}
	list.Set(typedNil, last)

	assert.NotPanics(t, func() { list.report(NotFound("location", "message")) })
	assert.Equal(t, 1, last.count)
}

// TestReport_PanickingReporter verifies that a reporter that panics does not
// panic the caller, and that the reporters after it still receive the error.
func TestReport_PanickingReporter(t *testing.T) {

	original := globalReporters.slice()
	t.Cleanup(func() { globalReporters.Set(original...) })

	first := &countingReporter{}
	last := &countingReporter{}
	globalReporters.Set(first, panickingReporter{}, last)

	assert.NotPanics(t, func() { Report(NotFound("location", "message")) })
	assert.Equal(t, 1, first.count)
	assert.Equal(t, 1, last.count)
}

// TestReporterList_NilList verifies that every method of a nil *reporterList returns without panic.
func TestReporterList_NilList(t *testing.T) {

	var list *reporterList

	assert.NotPanics(t, func() {
		list.Set(&countingReporter{})
		list.Add(&countingReporter{})
		list.Clear()
		list.report(NotFound("location", "message"))
	})

	assert.Equal(t, 0, list.Len())
	assert.Empty(t, list.slice())
}

// TestReporters_ReturnsCopy verifies that Reporters returns the current list, and that
// writing into the result does not change the published list.
func TestReporters_ReturnsCopy(t *testing.T) {

	original := Reporters()
	t.Cleanup(func() { SetReporters(original...) })

	first := &countingReporter{}
	second := &countingReporter{}
	SetReporters(first, second)

	result := Reporters()
	assert.Len(t, result, 2)
	assert.Same(t, first, result[0])

	result[0] = second
	assert.Same(t, first, Reporters()[0])

	SetReporters()
	assert.Empty(t, Reporters())
}

// TestReporters_SaveAndRestore verifies the pattern that Reporters exists for:
// a test replaces the list, and puts back what was there.
func TestReporters_SaveAndRestore(t *testing.T) {

	previous := Reporters()

	SetReporters(&countingReporter{})
	SetReporters(previous...)

	assert.Equal(t, previous, Reporters())
}

// TestReporterList_SetNotLostToAdd verifies that a Set racing an Add is never overwritten:
// the list ends as [new] or [new, added], and the old reporter is gone.
func TestReporterList_SetNotLostToAdd(t *testing.T) {

	for range 20000 {

		var list reporterList
		oldReporter := &countingReporter{}
		newReporter := &countingReporter{}
		list.Set(oldReporter)

		var waitGroup sync.WaitGroup

		waitGroup.Go(func() { list.Add(&countingReporter{}) })
		waitGroup.Go(func() { list.Set(newReporter) })
		waitGroup.Wait()

		result := list.slice()

		if !assert.False(t, containsReporter(result, oldReporter), "a Set was overwritten by an Add") {
			return
		}

		if !assert.Same(t, newReporter, result[0]) {
			return
		}
	}
}

// TestReporterList_ClearNotLostToAdd verifies that a Clear racing an Add is never overwritten:
// the list ends empty or as [added], and the old reporter is gone.
func TestReporterList_ClearNotLostToAdd(t *testing.T) {

	for range 20000 {

		var list reporterList
		oldReporter := &countingReporter{}
		list.Set(oldReporter)

		var waitGroup sync.WaitGroup

		waitGroup.Go(func() { list.Add(&countingReporter{}) })
		waitGroup.Go(func() { list.Clear() })
		waitGroup.Wait()

		if !assert.False(t, containsReporter(list.slice(), oldReporter), "a Clear was overwritten by an Add") {
			return
		}
	}
}

// containsReporter returns TRUE if the list contains this same reporter (compared by pointer).
func containsReporter(list []Reporter, target *countingReporter) bool {

	for _, reporter := range list {
		if reporter == Reporter(target) {
			return true
		}
	}

	return false
}
