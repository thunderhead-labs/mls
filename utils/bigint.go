package utils

import (
  "math/big"
  "errors"
  "database/sql/driver"
)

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
