package resources

type Resource interface {
	ResourceName() string
	Get(bunny *BunnyClient) (Resource, error)
	Put(bunny *BunnyClient, remote Resource) error
	PopulateGenerated(source Resource)
}
