package types

type Minter interface {
  GetMints() error
  ConfirmMints() error
}
