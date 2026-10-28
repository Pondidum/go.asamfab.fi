package resources

type Resource interface {
	ResourceName() string
	Get(apikey string) (Resource, error)

	Props() (map[string]any, error)
}
