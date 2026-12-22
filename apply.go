package main

import "asamfab/resources"

func apply(opts Options) error {
	config := Config()

	client := resources.NewBunny()
	remoteState, err := readRemoteState(client, config)
	if err != nil {
		return err
	}

	localState, err := combineState(config, remoteState)
	if err != nil {
		return err
	}

	diff, err := diffState(localState, remoteState)
	if err != nil {
		return err
	}

	for _, dr := range diff {
		if !dr.Different {
			continue
		}

		if err := dr.Local.Put(client, dr.Remote); err != nil {
			return err
		}
	}

	return nil
}
