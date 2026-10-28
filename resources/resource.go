package resources

type Resource interface {
	ResourceName() string
	Get(apikey string) (Resource, error)
}
