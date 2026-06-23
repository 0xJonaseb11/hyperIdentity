package ipfs

type StoredDocument struct {
	DocumentHash string `json:"documentHash"`
	IPFSCID      string `json:"ipfsCid"`
	Size         int64  `json:"size"`
}
