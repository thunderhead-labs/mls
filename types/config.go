package types

type MLSConfig struct {
  StflipAddress string `json:"stflip_address"`
  StflipABI string `json:"stflip_abi"`
  RebaserAddress string `json:"rebaser_address"`
  RebaserABI string `json:"rebaser_abi"`
  RebaserPK string `json:"rebaser_pk"`
  PrimaryNode string `json:"primary_node"`
  SecondaryNode string `json:"secondary_node"`
  RewardShare float64 `json:"reward_share"`
}
