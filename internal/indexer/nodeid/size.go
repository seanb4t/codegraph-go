package nodeid

import "fmt"

// MaxSize is the largest size, in bytes, of what the extraction of one file
// can give: its names, types and paths, RecordSize for each declaration and
// each reference, and ArgumentSize for each argument of a call. The source
// has at most 4 MiB, but one long name can come back in each reference, and
// each function around a call can give a reference of its own. So a small
// file can give gigabytes. One file just below the limit used at most 1.1 GB
// in a run. The largest real file among 740,000 gave 28 MiB.
const MaxSize = 64 << 20

// RecordSize is what a declaration or a reference counts besides its text.
// With it, a file with many short references and a file with a few long
// names use about the same memory at the limit.
const RecordSize = 96

// ArgumentSize is what an argument of a call counts besides its type. Each
// function around a call repeats the arguments, and one without a type has
// no text.
const ArgumentSize = 16

// ErrTooLarge is the error of a file whose extraction stopped because of
// MaxSize. Its text is the reason that a user reads.
var ErrTooLarge = fmt.Errorf("its symbols and references add up to more than %d MiB", MaxSize>>20)

// tooLarge is the panic that stops an extraction.
type tooLarge struct{}

// Bounded calls f and returns its error, or ErrTooLarge when the file
// passed MaxSize in f. An extraction runs in it. A panic of any other kind
// goes on.
func Bounded(f func() error) (err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case tooLarge:
			err = ErrTooLarge
		default:
			panic(p)
		}
	}()
	return f()
}

// CheckSize stops the extraction when size is above MaxSize: it does not
// return, and Bounded returns ErrTooLarge.
func CheckSize(size int) {
	if size > MaxSize {
		panic(tooLarge{})
	}
}

// AddSize counts size bytes that the extraction of the file holds from now
// on and that are no text of its result, and stops the extraction when the
// total is above MaxSize (CheckSize). Call it for each text as soon as it
// exists, so that an extraction holds at most the limit and one more text.
func (a *Allocator) AddSize(size int) { a.add(size, 0) }

// AddRecord counts a declaration or a reference with size bytes of text.
func (a *Allocator) AddRecord(size int) { a.add(RecordSize, size) }

// AddArgument counts an argument with size bytes of text.
func (a *Allocator) AddArgument(size int) { a.add(ArgumentSize, size) }

// add counts text bytes that the result holds, and besides bytes that it
// does not hold.
func (a *Allocator) add(besides, text int) {
	a.besides += besides
	a.size += besides + text
	CheckSize(a.size)
}
