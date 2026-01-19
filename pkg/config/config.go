

package config

var (
	closeFns []func()
	called   bool
)

type Option func()

// New create a singleton config struct
func New(fn ...Option) {
	if called {
		return
	}

	called = true
	for _, v := range fn {
		v()
	}
}

// Close closes all resources
func Close() {
	for _, v := range closeFns {
		v()
	}
}