package asset

import "errors"

var ErrInvalidAsset = errors.New("asset name, category required & quantity/price must be >= 0")
