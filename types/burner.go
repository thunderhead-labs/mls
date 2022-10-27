package types

type Burner interface {
  GetBurns(height uint64) error
  ConfirmBurns(height uint64) error
}
