package resources

import "os"

type Resource interface {
	ResourceName() string
	Get(bunny *BunnyClient) (Resource, error)
	Put(bunny *BunnyClient, remote Resource) error
	PopulateGenerated(source Resource)
}

func NewBunny() *BunnyClient {
	return &BunnyClient{
		Apikey: os.Getenv("BUNNY_APIKEY"),
	}
}

type BunnyClient struct {
	Apikey string
}
