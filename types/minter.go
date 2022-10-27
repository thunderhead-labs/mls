package types

type Minter interface {
  GetMints(height uint64) error
  ConfirmMints(height uint64) error
}
