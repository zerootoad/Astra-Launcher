package assets

type Asset struct {
	Hash string `json:"hash"`
	Size int    `json:"size"`
}

type AssetIndexDetails struct {
	ID        string `json:"id"`
	Sha1      string `json:"sha1"`
	Size      int    `json:"size"`
	TotalSize int    `json:"totalSize"`
	URL       string `json:"url"`
}

type Index struct {
	Objects    map[string]Asset `json:"objects"`
	AssetIndex AssetIndexDetails
}
