package main

// Windows reports a closed output pipe directly from Write.
func notifyBrokenPipe() func() { return func() {} }
