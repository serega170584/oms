package mountebank

type Params func(test *ConfigureClient)

// WithMbPort initialize mountebank port for setting of mock server.
func WithMbPort(port int) Params {
	return func(test *ConfigureClient) {
		test.mbPort = port
	}
}

// WithScheme initialize scheme of mock server.
func WithScheme(scheme string) Params {
	return func(test *ConfigureClient) {
		test.scheme = scheme
	}
}

// WithHost initialize host of mock server.
func WithHost(host string) Params {
	return func(test *ConfigureClient) {
		test.host = host
	}
}
