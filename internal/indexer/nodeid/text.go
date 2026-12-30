package nodeid

import "errors"

// MaxText is the largest number of bytes that the names and types of one
// file can have. Each reference holds its own copy of a type name in the
// later passes, and the qualified name of a member holds the name of its
// owner. So a small file can give gigabytes of text. A run uses up to 11
// times the text of its largest file, and the largest real file among 85,000
// gave 12 MB.
const MaxText = 64 << 20

// ErrTooMuchText is the error of a file whose extraction stopped because of
// MaxText. Its text is the reason that a user reads.
var ErrTooMuchText = errors.New("its names and types add up to more than 64 MiB")

// tooMuchText is the panic that stops an extraction.
type tooMuchText struct{}

// Bounded calls f and returns its error, or ErrTooMuchText when the text of
// the file passed MaxText in f. An extraction runs in it. A panic of any
// other kind goes on.
func Bounded(f func() error) (err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case tooMuchText:
			err = ErrTooMuchText
		default:
			panic(p)
		}
	}()
	return f()
}

// checkText stops the extraction when size is above MaxText.
func checkText(size int) {
	if size > MaxText {
		panic(tooMuchText{})
	}
}

// AddText counts size bytes of names or types that the extraction of the
// file holds from now on. It does not return when the total is above
// MaxText: the extraction stops, and Bounded returns ErrTooMuchText. Call it
// before a text is built from others.
func (a *Allocator) AddText(size int) {
	a.text += size
	checkText(a.text)
}
