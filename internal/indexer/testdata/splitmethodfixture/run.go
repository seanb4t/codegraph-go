package splitmethod

// Run calls Hello, which Derived has only through the Base it embeds.
func (d Derived) Run() string {
	return d.Hello()
}

// Check calls Hello through a chain of fields whose type no file declares.
// The call stays unresolved, although the Base that Derived embeds has a
// Hello: the receiver is not the Derived that Check is called on.
func (d Derived) Check() string {
	return d.inner.value.Hello()
}
