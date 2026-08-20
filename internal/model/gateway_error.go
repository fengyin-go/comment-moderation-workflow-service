package model

import (
	"errors"
	"fmt"
)

type GatewayError struct{ Kind, Message string }

func (e *GatewayError) Error() string { return e.Message }

func NormalizeGatewayError(err error) error {
	if err == nil {
		return nil
	}
	// 保留原始错误类型，使 IsBusinessGatewayError 能通过 errors.As 识别业务拒绝。
	return fmt.Errorf("%w", err)
}

func IsBusinessGatewayError(err error) bool {
	var target *GatewayError
	return errors.As(err, &target) && target.Kind == "business"
}
