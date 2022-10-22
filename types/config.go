package types

type MLSConfig struct {
  MLSAddress string `json:"stflip_address"`
  RebaserAddress string `json:"rebaser_address"`
  RebaserABI string `json:"rebaser_abi"`
  RebaserPK string `json:"rebaser_pk"`
  PrimaryNode string `json:"primary_node"`
  SecondaryNode string `json:"secondary_node"`
  RewardShare float64 `json:"reward_share"`
}
