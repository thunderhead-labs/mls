package utils

import (
	"database/sql/driver"
	"errors"
	"math/big"
)

// BigInt is a wrapper around big.Int that implements the sql.Scanner and driver.Valuer interfaces, gorm does not support BigInts by default
type BigInt big.Int

func (b BigInt) Value() (driver.Value, error) {
	i := big.Int(b)
	return i.String(), nil
}

func (b *BigInt) Scan(src interface{}) error {
	str, ok := src.(string)
	if !ok {
		return errors.New("failed to convert src to string")
	}

	i := big.Int(*b)
	i.SetString(str, 10)
	*b = (BigInt)(i)

	return nil
}
