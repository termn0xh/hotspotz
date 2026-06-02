package ui

// Live is interactive (terminal clear + SIGINT handling) and requires a real
// TTY + signal delivery, which makes it impractical to unit-test in a standard
// go test runner. Manual / integration testing is the appropriate approach.
