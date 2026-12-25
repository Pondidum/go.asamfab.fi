package main

import (
	"asamfab/resources"
	"fmt"
)

func applyAction(client *resources.BunnyClient, dr diffResult) error {
	if !dr.Different {
		return nil
	}

	if err := dr.Local.Put(client, dr.Remote); err != nil {
		return err
	}

	return nil
}

func planAction(client *resources.BunnyClient, dr diffResult) error {
	fmt.Printf("%T.%s: ", dr.Local, dr.Local.ResourceName())
	if dr.Different {
		fmt.Println("changed")
	} else {
		fmt.Println("No changes")
	}
	return nil
}
