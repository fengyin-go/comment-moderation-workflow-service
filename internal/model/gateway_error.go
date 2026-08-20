package model

import "errors"

type GatewayError struct{ Kind, Message string }

func (e *GatewayError) Error() string { return e.Message }

func NormalizeGatewayError(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(err.Error())
}

func IsBusinessGatewayError(err error) bool {
	var target *GatewayError
	return errors.As(err, &target) && target.Kind == "business"
}
