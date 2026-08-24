package model

import "fmt"

func flattenInErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("input rejected")
}
