package metrics

var defaultRegistry = NewRegistry()

func Default() *Registry {
	return defaultRegistry
}
