package types

type Burner interface {
  GetBurns(height int64) error
  ConfirmBurns(height int64) error
}
