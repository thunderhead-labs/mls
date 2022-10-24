package types

type Minter interface {
  GetMints(height int64) error
  ConfirmMints(height int64) error
}
