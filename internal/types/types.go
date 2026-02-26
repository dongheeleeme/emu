package types

type RunningEmulator struct {
	Serial  string
	State   string
	AvdName string
}

type ForegroundApp struct {
	Package  string
	Activity string
}
