package types

type Rebaser interface {
	Rebase(height uint64) error
}
