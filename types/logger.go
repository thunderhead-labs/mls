package types

type Logger interface{
  Info(...interface{})
  Debug(...interface{})
  Error(...interface{})
  Fatal(...interface{})
  Send(...interface{})
}
