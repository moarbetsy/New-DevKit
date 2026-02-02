package core

import "fmt"

var validProfiles = map[string]bool{
	"workstation": true,
	"team":        true,
	"ci":          true,
}

func ValidProfile(p string) error {
	if !validProfiles[p] {
		return fmt.Errorf("invalid profile: %q (use workstation|team|ci)", p)
	}
	return nil
}
