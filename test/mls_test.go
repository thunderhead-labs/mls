package test 

import (
  "testing"
  "context"
)

func TestInitialize(t *testing.T) {
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()

  m, err := CreateTestMLS(t, ctx)
  if err != nil {
    t.Fatal(err)
  }

  m.InitializeState()
}
